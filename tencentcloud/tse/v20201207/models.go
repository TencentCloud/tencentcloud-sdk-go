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

package v20201207

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AIGWAISourceProbeInfo struct {
	// <p>探测到的数据库服务端版本</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>本次探测的连接耗时（毫秒）</p>
	LatencyMs *int64 `json:"LatencyMs,omitnil,omitempty" name:"LatencyMs"`
}

type AIGWAKSKCredentialConfig struct {
	// <p>AccessKeyId</p>
	AccessKeyId *string `json:"AccessKeyId,omitnil,omitempty" name:"AccessKeyId"`

	// <p>SecretAccessKey</p>
	SecretAccessKey *string `json:"SecretAccessKey,omitnil,omitempty" name:"SecretAccessKey"`
}

type AIGWAllowedModel struct {
	// <p>模型名称。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>模型供应商标识；请求按所属接口要求填写，历史响应可能省略。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`
}

type AIGWAuthModelScopeItem struct {
	// <p>授权主体 ID，如消费者组、消费者</p>
	PrincipalId *string `json:"PrincipalId,omitnil,omitempty" name:"PrincipalId"`

	// <p>授权主体名称，如消费者组、消费者</p>
	PrincipalName *string `json:"PrincipalName,omitnil,omitempty" name:"PrincipalName"`

	// <p>模型范围原始配置</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>MAG 已展开、保序去重后的可用模型名称列表</p>
	EffectiveModelNames []*string `json:"EffectiveModelNames,omitnil,omitempty" name:"EffectiveModelNames"`

	// <p>最终生效的模型与供应商明细。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`
}

type AIGWAutoRouteConfig struct {
	// <p>默认模型服务 ID，属于该实例。意图未命中、低于置信度阈值或识别失败时转发到这里。</p>
	DefaultModelServiceId *string `json:"DefaultModelServiceId,omitnil,omitempty" name:"DefaultModelServiceId"`

	// <p>运行时意图识别使用的模型服务 ID，须属于当前网关。</p>
	IntentModelServiceId *string `json:"IntentModelServiceId,omitnil,omitempty" name:"IntentModelServiceId"`

	// <p>至少 2 条，意图不能重复，目标至少覆盖 2 个不同的模型服务。规则条数上限按网关实例的 AutoRouteRuleCount 配额校验。</p>
	Rules []*AIGWAutoRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>创建和修改必填，0～1。</p>
	ConfidenceThreshold *float64 `json:"ConfidenceThreshold,omitnil,omitempty" name:"ConfidenceThreshold"`

	// <p>默认模型服务名称。仅查询返回，保存时忽略。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultModelServiceName *string `json:"DefaultModelServiceName,omitnil,omitempty" name:"DefaultModelServiceName"`

	// <p>意图识别模型服务名称。仅查询返回，保存时忽略。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentModelServiceName *string `json:"IntentModelServiceName,omitnil,omitempty" name:"IntentModelServiceName"`

	// <p>是否开启智能压缩，缺省 false。开启后平台按内置配置压缩工具结果内容，按内容形态自动选择压缩器，CCR 可找回原文；要求实例具备上下文压缩资格，不满足时返回 OperationDenied.OperationDenied。修改模型 API 时按完整替换，不传等同关闭；路由策略改为非 AUTO 时自动关闭。查询返回当前开关，生效进度见 CompressionStatus。</p>
	CompressionEnabled *bool `json:"CompressionEnabled,omitnil,omitempty" name:"CompressionEnabled"`

	// <p>智能压缩状态，只读，仅查询返回，提交时忽略。取值：Disabled 未开启；Enabling 开启中（资源准备与配置下发进行中）；Enabled 已生效；Disabling 关闭中；Failed 失败（原因见 CompressionError）。</p>
	CompressionStatus *string `json:"CompressionStatus,omitnil,omitempty" name:"CompressionStatus"`

	// <p>智能压缩失败原因，只读，仅查询返回，提交时忽略。CompressionStatus 为 Failed 时为脱敏后的失败原因，最长 256 字符；其他状态为空字符串。</p>
	CompressionError *string `json:"CompressionError,omitnil,omitempty" name:"CompressionError"`
}

type AIGWAutoRouteRule struct {
	// <p>目标模型服务 ID，必须属于该模型 API 的 ListModelServiceId。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>内置意图代码，与 IntentId 二选一。</p><p>枚举值：</p><ul><li>Coder： 代码编写</li><li>Math： 数学计算</li><li>Translation： 翻译</li><li>Flash： 快速问答</li><li>Complex： 复杂推理</li></ul>
	IntentCode *string `json:"IntentCode,omitnil,omitempty" name:"IntentCode"`

	// <p>自定义意图 ID，与 IntentCode 二选一。</p>
	IntentId *string `json:"IntentId,omitnil,omitempty" name:"IntentId"`

	// <p>意图展示名。仅查询返回，保存时忽略。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	IntentName *string `json:"IntentName,omitnil,omitempty" name:"IntentName"`

	// <p>目标模型服务名称。仅查询返回，保存时忽略。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>目标服务当前的指定模型名。仅查询返回，保存时忽略。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>规则来源。不传时保存 Manual。枚举值：Recommend 智能推荐，Manual 手动添加。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`
}

type AIGWBasicCredentialConfig struct {
	// <p>密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`
}

type AIGWBearerTokenCredentialConfig struct {
	// <p>Token凭证</p>
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type AIGWCAMCredentialConfig struct {
	// <p>SecretId</p>
	SecretId *string `json:"SecretId,omitnil,omitempty" name:"SecretId"`

	// <p>SecretKey</p>
	SecretKey *string `json:"SecretKey,omitnil,omitempty" name:"SecretKey"`
}

type AIGWCacheAwareRouteCandidate struct {
	// <p>模型服务ID</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>模型服务名称</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWCacheAwareRouteConfig struct {
	// <p>前缀缓存感知路由模型服务列表</p>
	Candidates []*AIGWCacheAwareRouteCandidate `json:"Candidates,omitnil,omitempty" name:"Candidates"`
}

type AIGWConsumerModelScope struct {
	// <p>消费者模型生效范围类型</p><p>枚举值：</p><ul><li>INHERIT： 继承所在消费者组的生效模型范围</li><li>ALLOWLIST： 自定义白名单，必须 ⊆ 所在组针对该资源的生效模型集合</li></ul>
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// <p>模型授权白名单列表</p>
	AllowList []*string `json:"AllowList,omitnil,omitempty" name:"AllowList"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type AIGWCrossServiceFallbackConfig struct {
	// <p>触发条件</p><p>枚举值：</p><ul><li>ServiceUnavailable： 服务不可用</li><li>ConnectionTimeout： 连接超时</li><li>RateLimited： 限流</li></ul>
	TriggerConditions []*string `json:"TriggerConditions,omitnil,omitempty" name:"TriggerConditions"`

	// <p>fallback 服务链</p>
	FallbackServiceChain []*AIGWFallbackServiceItem `json:"FallbackServiceChain,omitnil,omitempty" name:"FallbackServiceChain"`

	// <p>额度降级触发配置</p>
	QuotaFallbackTrigger *AIGWLLMQuotaFallbackTrigger `json:"QuotaFallbackTrigger,omitnil,omitempty" name:"QuotaFallbackTrigger"`
}

type AIGWCustomDesensitizeRule struct {
	// <p>规则名称，同一配置内唯一，最长 64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>RE2 兼容的正则表达式</p>
	Pattern *string `json:"Pattern,omitnil,omitempty" name:"Pattern"`

	// <p>日志场景为掩码格式，转发场景为占位符；最长 64</p>
	MaskFormat *string `json:"MaskFormat,omitnil,omitempty" name:"MaskFormat"`

	// <p>单条自定义规则是否启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type AIGWCustomHeaderCredentialConfig struct {
	// <p>Header名</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>Header值</p>
	HeaderValue *string `json:"HeaderValue,omitnil,omitempty" name:"HeaderValue"`
}

type AIGWFallbackServiceItem struct {
	// <p>模型服务 Id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>模型服务名</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWForwardDesensitizeConfig struct {
	// <p>转发脱敏配置总开关</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>内置规则类型：Phone、IdCard、BankCard、Email、IP、Name</p>
	PredefinedRuleTypes []*string `json:"PredefinedRuleTypes,omitnil,omitempty" name:"PredefinedRuleTypes"`

	// <p>自定义规则，最多 20 条</p>
	CustomRules []*AIGWCustomDesensitizeRule `json:"CustomRules,omitnil,omitempty" name:"CustomRules"`

	// <p>内置规则占位符格式，最长 32；为空时默认 [{type}]</p>
	PlaceholderFormat *string `json:"PlaceholderFormat,omitnil,omitempty" name:"PlaceholderFormat"`

	// <p>脱敏失败处理：Reject（拒绝请求）或 Skip（跳过脱敏并转发）</p>
	OnFailure *string `json:"OnFailure,omitnil,omitempty" name:"OnFailure"`
}

type AIGWIntentRoute struct {
	// <p>意图识别模型id</p>
	IntentModelServiceId *string `json:"IntentModelServiceId,omitnil,omitempty" name:"IntentModelServiceId"`

	// <p>置信度</p>
	ConfidenceThreshold *float64 `json:"ConfidenceThreshold,omitnil,omitempty" name:"ConfidenceThreshold"`

	// <p>默认服务id</p>
	DefaultModelServiceId *string `json:"DefaultModelServiceId,omitnil,omitempty" name:"DefaultModelServiceId"`

	// <p>规则</p>
	Rules []*AIGWIntentRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>默认路由目标 DefaultModelServiceId 对应的标准模型名称；为空表示未配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	DefaultStandardModelName *string `json:"DefaultStandardModelName,omitnil,omitempty" name:"DefaultStandardModelName"`

	// <p>执行意图识别的 IntentModelServiceId 对应的标准模型名称；为空表示未配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	IntentStandardModelName *string `json:"IntentStandardModelName,omitnil,omitempty" name:"IntentStandardModelName"`
}

type AIGWIntentRouteRule struct {
	// <p>意图编码</p><p>枚举值：</p><ul><li>Coder： 代码编写</li><li>Math： 数学计算</li><li>Translation： 翻译</li><li>Flash： 快速问答</li><li>Complex： 复杂推理</li></ul>
	IntentCode *string `json:"IntentCode,omitnil,omitempty" name:"IntentCode"`

	// <p>模型服务id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>意图ID</p>
	IntentId *string `json:"IntentId,omitnil,omitempty" name:"IntentId"`

	// <p>意图名称</p>
	IntentName *string `json:"IntentName,omitnil,omitempty" name:"IntentName"`

	// <p>当前意图路由规则中目标 ModelServiceId 对应的标准模型名称；为空表示未配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`

	// <p>意图路由的二级路由配置</p>
	Target *AIGWIntentRouteTarget `json:"Target,omitnil,omitempty" name:"Target"`
}

type AIGWIntentRouteTarget struct {
	// <p>二级路由的策略</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>权重路由配置</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>延迟路由配置</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`
}

type AIGWJWTCredentialConfig struct {
	// <p>签名算法，取值：HS256 HS384 HS512 RS256 RS384 RS512 ES256 ES384 ES512</p>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// <p>JWT 消费者标识，iss claim</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>RS/ES PEM 格式公钥，仅 Algorithm 为 RS256/RS384/RS512/ES256/ES384/ES512 时必填；HS* 时留空</p>
	RSAPublicKey *string `json:"RSAPublicKey,omitnil,omitempty" name:"RSAPublicKey"`

	// <p>HS 对称密钥，仅 Algorithm 为 HS256/HS384/HS512 时必填；RS/ES* 时留空</p>
	Secret *string `json:"Secret,omitnil,omitempty" name:"Secret"`
}

type AIGWKVMatch struct {
	// <p>键</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>操作类型</p>
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`
}

type AIGWLLMHealthCheckSetting struct {
	// <p>检查失败阈值</p>
	HealthCheckFailThreshold *uint64 `json:"HealthCheckFailThreshold,omitnil,omitempty" name:"HealthCheckFailThreshold"`

	// <p>检查间隔</p>
	HealthCheckIntervalSecond *uint64 `json:"HealthCheckIntervalSecond,omitnil,omitempty" name:"HealthCheckIntervalSecond"`

	// <p>检查恢复阈值</p>
	HealthCheckRecoverThreshold *uint64 `json:"HealthCheckRecoverThreshold,omitnil,omitempty" name:"HealthCheckRecoverThreshold"`

	// <p>检查超时时间</p>
	HealthCheckTimeout *uint64 `json:"HealthCheckTimeout,omitnil,omitempty" name:"HealthCheckTimeout"`

	// <p>检查路径</p>
	HealthCheckPath *string `json:"HealthCheckPath,omitnil,omitempty" name:"HealthCheckPath"`
}

type AIGWLLMModelServiceSubRoute struct {
	// <p>生效的路由算法类型：权重路由，模型名称路由、参数路由等Weighted/ModelName/Query (预留多个，暂时只能填写一个)</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>权重路由配置，最多10个</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>延迟路由</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`

	// <p>指定模型路由（暂时只用在Token长度路由时的子路由选择）</p>
	ModelServiceConfig *AIGWRouteModelServiceConfig `json:"ModelServiceConfig,omitnil,omitempty" name:"ModelServiceConfig"`
}

type AIGWLLMQuotaFallbackTrigger struct {
	// <p>配额感知阈值百分比（RPM 与 TPM 共用）</p><p>取值范围：[0, 99]</p>
	ThresholdPercent *int64 `json:"ThresholdPercent,omitnil,omitempty" name:"ThresholdPercent"`

	// <p>检查维度策略</p><p>枚举值：</p><ul><li>AnyInsufficient：  RPM 或 TPM 任一不足即触发</li><li>AllInsufficient： RPM 和 TPM 同时不足才触发</li></ul>
	CheckDimension *string `json:"CheckDimension,omitnil,omitempty" name:"CheckDimension"`
}

type AIGWLLMQuotaLimit struct {
	// <p>该模型服务每分钟请求数上限，0 表示该维度不限</p>
	RPMLimit *int64 `json:"RPMLimit,omitnil,omitempty" name:"RPMLimit"`

	// <p>该模型服务每分钟 Token 数上限，0 表示该维度不限</p>
	TPMLimit *int64 `json:"TPMLimit,omitnil,omitempty" name:"TPMLimit"`

	// <p>并发数限流</p>
	ConcurrentCountLimit *int64 `json:"ConcurrentCountLimit,omitnil,omitempty" name:"ConcurrentCountLimit"`
}

type AIGWLatencyPriorityConfig struct {
	// <p>路由规则列表</p>
	Rules []*AIGWLatencyPriorityRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>延迟指标</p><p>枚举值：</p><ul><li>LLMLatency： LLM 延迟</li><li>NetworkLatency： 网络延迟</li></ul>
	LatencyMetric *string `json:"LatencyMetric,omitnil,omitempty" name:"LatencyMetric"`

	// <p>路由策略</p><p>枚举值：</p><ul><li>FastMode： 快速模式</li><li>BalanceMode： 均衡模式</li></ul>
	RouteMode *string `json:"RouteMode,omitnil,omitempty" name:"RouteMode"`

	// <p>网络延迟探测间隔</p><p>单位：毫秒</p>
	ProbeIntervalMs *int64 `json:"ProbeIntervalMs,omitnil,omitempty" name:"ProbeIntervalMs"`

	// <p>网络延迟探测超时时间</p><p>单位：毫秒</p>
	ProbeTimeoutMs *int64 `json:"ProbeTimeoutMs,omitnil,omitempty" name:"ProbeTimeoutMs"`
}

type AIGWLatencyPriorityRouteRule struct {
	// <p>模型服务id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type AIGWLengthLimitConfig struct {
	// <p>是否开启输入长度限制</p>
	EnableInputLimit *bool `json:"EnableInputLimit,omitnil,omitempty" name:"EnableInputLimit"`

	// <p>最大输入长度字符数</p>
	MaxInputChars *uint64 `json:"MaxInputChars,omitnil,omitempty" name:"MaxInputChars"`
}

type AIGWLoadBalanceConfig struct {
	// <p>负载均衡类型</p><p>枚举值：</p><ul><li>RoundRobin： 轮询</li><li>WeightedRoundRobin： 加权轮询</li><li>LeastConnections： 最少连接</li><li>Random： 随机</li></ul><p>默认值：RoundRobin</p>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`
}

type AIGWLogConfig struct {
	// <p>是否开启请求 payload 记录日志</p>
	EnableRequestLogPayloads *bool `json:"EnableRequestLogPayloads,omitnil,omitempty" name:"EnableRequestLogPayloads"`

	// <p>是否开启响应 payload 记录日志</p>
	EnableResponseLogPayloads *bool `json:"EnableResponseLogPayloads,omitnil,omitempty" name:"EnableResponseLogPayloads"`

	// <p>日志记录的请求body的最大字节数</p><p>取值范围：[512, 1048576]</p><p>EnableRequestLogPayloads 为true时必填</p>
	RequestLogPayloadMaxSize *int64 `json:"RequestLogPayloadMaxSize,omitnil,omitempty" name:"RequestLogPayloadMaxSize"`

	// <p>日志记录的响应body的最大字节数</p><p>取值范围：[512, 1048576]</p><p>EnableResponseLogPayloads 为true时必填</p>
	ResponseLogPayloadMaxSize *int64 `json:"ResponseLogPayloadMaxSize,omitnil,omitempty" name:"ResponseLogPayloadMaxSize"`

	// <p>请求 payload access log 输出模式。MCP情况下不需要传入</p><p>枚举值：</p><ul><li>raw： access log 中 body 记录客户端原始请求</li><li>processed： access log 中 body 记录 AI 网关协议适配、改写、归一化后的 OpenAI-compatible 内容</li></ul>
	RequestLogPayloadMode *string `json:"RequestLogPayloadMode,omitnil,omitempty" name:"RequestLogPayloadMode"`

	// <p>上游原始 payload access log 输出模式。MCP情况下不需要传入</p><p>枚举值：</p><ul><li>raw： access log 中 body 记录客户端原始上游响应</li><li>processed： access log 中 body 记录 AI 网关协议适配、改写、归一化后的 OpenAI-compatible 内容</li></ul>
	ResponseLogPayloadMode *string `json:"ResponseLogPayloadMode,omitnil,omitempty" name:"ResponseLogPayloadMode"`

	// <p>请求 Body 大小裁剪策略</p><p>枚举值：</p><ul><li>Bounded： 裁剪大小</li><li>UnBounded： 不裁剪大小</li></ul>
	RequestLogPayloadTruncationPolicy *string `json:"RequestLogPayloadTruncationPolicy,omitnil,omitempty" name:"RequestLogPayloadTruncationPolicy"`

	// <p>响应 Body 大小裁剪策略</p><p>枚举值：</p><ul><li>Bounded： 裁剪大小</li><li>UnBounded： 不裁剪大小</li></ul>
	ResponseLogPayloadTruncationPolicy *string `json:"ResponseLogPayloadTruncationPolicy,omitnil,omitempty" name:"ResponseLogPayloadTruncationPolicy"`
}

type AIGWLogDesensitizeConfig struct {
	// <p>日志脱敏配置总开关</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>内置规则类型：Phone、IdCard、BankCard、Email、IP、Name</p>
	PredefinedRuleTypes []*string `json:"PredefinedRuleTypes,omitnil,omitempty" name:"PredefinedRuleTypes"`

	// <p>自定义规则，最多 20 条</p>
	CustomRules []*AIGWCustomDesensitizeRule `json:"CustomRules,omitnil,omitempty" name:"CustomRules"`

	// <p>脱敏方向：Request、Response；为空时默认两者</p>
	Scope []*string `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type AIGWModelNameRoute struct {
	// <p>模型名称和别名列表；对象存在即启用</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`
}

type AIGWModelRewriteRule struct {
	// <p>原始模型</p>
	SourceModel *string `json:"SourceModel,omitnil,omitempty" name:"SourceModel"`

	// <p>目标模型</p>
	TargetModel *string `json:"TargetModel,omitnil,omitempty" name:"TargetModel"`
}

type AIGWModelScope struct {
	// <p>范围类型</p><p>枚举值：</p><ul><li>ALL： 允许全部访问</li><li>ALLOWLIST： 允许访问的模型列表</li><li>MAG： 模型访问组</li></ul>
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// <p>允许访问的模型列表，ScopeType=ALLOWLIST时设置</p>
	AllowList []*string `json:"AllowList,omitnil,omitempty" name:"AllowList"`

	// <p>模型访问组，ScopeType=MAG时设置</p>
	MagRefs []*string `json:"MagRefs,omitnil,omitempty" name:"MagRefs"`

	// <p>允许访问的模型与供应商列表；设置后以该列表作为模型范围。</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`

	// <p>ALL 或 MAG 范围的统一时间窗，与 ModelTimeWindows 互斥。</p>
	TimeWindow *AIGWTimeWindowConfig `json:"TimeWindow,omitnil,omitempty" name:"TimeWindow"`

	// <p>ALLOWLIST 范围内各模型与供应商组合的时间窗。</p>
	ModelTimeWindows []*AIGWModelTimeWindow `json:"ModelTimeWindows,omitnil,omitempty" name:"ModelTimeWindows"`
}

type AIGWModelTimeWindow struct {
	// <p>模型名称。</p>
	Model *string `json:"Model,omitnil,omitempty" name:"Model"`

	// <p>模型供应商标识；请求按所属接口要求填写，历史响应可能省略。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>是否启用时间窗；false 表示不限制时间。</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>同一挂载点内的时间窗规则，满足任一规则即有效，最多 3 条。</p>
	Rules []*AIGWTimeWindowRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWOAuthCredentialConfig struct {
	// <p>OAuth2 client_id</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>OAuth2 client_secret</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// <p>OAuth2 授权回调地址</p>
	RedirectURIs *string `json:"RedirectURIs,omitnil,omitempty" name:"RedirectURIs"`
}

type AIGWOIDCCredentialConfig struct {
	// <p>IdP 注册的 client_id</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>IdP 注册的 client_secret</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// <p>IdP Issuer URL</p>
	IssuerURL *string `json:"IssuerURL,omitnil,omitempty" name:"IssuerURL"`

	// <p>IdP 中该用户的 claim 值</p>
	ConsumerClaimValue *string `json:"ConsumerClaimValue,omitnil,omitempty" name:"ConsumerClaimValue"`
}

type AIGWPriorityScheduleConfig struct {
	// <p>是否开启优先级调度</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type AIGWQueryParamCredentialConfig struct {
	// <p>参数名</p>
	ParamName *string `json:"ParamName,omitnil,omitempty" name:"ParamName"`

	// <p>参数值</p>
	ParamValue *string `json:"ParamValue,omitnil,omitempty" name:"ParamValue"`
}

type AIGWRerankMaxDocumentsConfig struct {
	// <p>启用最大文档数限制</p>
	EnableMaxDocuments *bool `json:"EnableMaxDocuments,omitnil,omitempty" name:"EnableMaxDocuments"`

	// <p>Rerank场景最大文档数限制</p>
	MaxDocumentValue *int64 `json:"MaxDocumentValue,omitnil,omitempty" name:"MaxDocumentValue"`
}

type AIGWRouteModelServiceConfig struct {
	// <p>模型服务名字</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`
}

type AIGWRouteSessionAffinityConfig struct {
	// <p>是否开启会话亲和</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>亲和参数类型</p><p>枚举值：</p><ul><li>header： 请求头</li><li>consumer： 消费者</li></ul>
	SessionKeySource *string `json:"SessionKeySource,omitnil,omitempty" name:"SessionKeySource"`

	// <p>亲和有效时间</p><p>单位：秒（s）</p>
	TTLSeconds *int64 `json:"TTLSeconds,omitnil,omitempty" name:"TTLSeconds"`

	// <p>请求头参数名</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`
}

type AIGWSensitiveWordRoute struct {
	// <p>是否开启</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>模型API ID列表</p>
	ModelServiceRefs []*string `json:"ModelServiceRefs,omitnil,omitempty" name:"ModelServiceRefs"`

	// <p>查询接口会返回模型API的Name列表</p>
	ModelServiceNames []*string `json:"ModelServiceNames,omitnil,omitempty" name:"ModelServiceNames"`

	// <p>路由方式</p><p>枚举值：</p><ul><li>Weighted： 权重路由</li><li>ModelName： 按模型名称路由</li></ul>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>权重路由配置</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>路由名称路由配置</p>
	ModelNameConfig []*CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy `json:"ModelNameConfig,omitnil,omitempty" name:"ModelNameConfig"`

	// <p>敏感词路由单模型直选时的标准模型名称。仅在 Enabled=true、SelectedTypes 为空且 ModelServiceRefs 只有一个模型服务时可设置；使用 Weighted 或 ModelName 策略时应在相应配置条目中填写。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type AIGWSimpleSecretKey struct {
	// <p>密钥ID</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>密钥名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>启用状态</p><p>枚举值：</p><ul><li>Enable： 启动</li><li>Disable： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>密钥类型</p><p>枚举值：</p><ul><li>ApiKey： ApiKey类型</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>创建时间</p><p>参数格式：2026-09-03 14:11:05</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`
}

type AIGWSmartBalanceConfig struct {
	// <p>负载均衡类型</p><p>枚举值：</p><ul><li>LeastRequests： 最少运行请求</li><li>LeastQueued： 最少排队请求</li><li>LeastTTFT： 最少TTFT</li><li>LeastTPOT： 最少TPOT</li></ul>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`
}

type AIGWTagFilter struct {
	// <p>匹配策略</p><p>枚举值：</p><ul><li>AND： 并</li><li>OR： 或</li></ul>
	MatchStrategy *string `json:"MatchStrategy,omitnil,omitempty" name:"MatchStrategy"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type AIGWTimeWindowConfig struct {
	// <p>是否启用时间窗；false 表示不限制时间。</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>同一挂载点内的时间窗规则，满足任一规则即有效，最多 3 条。</p>
	Rules []*AIGWTimeWindowRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWTimeWindowRule struct {
	// <p>时间窗规则名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>时间窗规则优先级，未指定时按 100 处理。</p>
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>生效星期列表，1 表示周一，7 表示周日。</p>
	Weekdays []*int64 `json:"Weekdays,omitnil,omitempty" name:"Weekdays"`

	// <p>规则开始时间，格式 HH:mm。</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>规则结束时间，格式 HH:mm。</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>只读；按网关时区计算当前是否命中规则，请求传入时忽略。</p>
	CurrentHit *bool `json:"CurrentHit,omitnil,omitempty" name:"CurrentHit"`
}

type AIGWTokenLengthRoute struct {
	// <p>默认tokenizer编码器</p><p>枚举值：</p><ul><li>o200k_base： OpenApi o200k_base</li><li>cl100k_base： OpenApi cl100k_base</li><li>p50k_base： OpenApi p50k_base</li><li>r50k_base： OpenApi r50k_base</li></ul>
	DefaultEncodingName *string `json:"DefaultEncodingName,omitnil,omitempty" name:"DefaultEncodingName"`

	// <p>token 计数失败、规则为空或未命中任何规则时执行的默认二级路由（暂时只能选择一个指定模型路由）</p>
	DefaultTarget *AIGWLLMModelServiceSubRoute `json:"DefaultTarget,omitnil,omitempty" name:"DefaultTarget"`

	// <p>规则</p>
	Rules []*AIGWTokenLengthRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

type AIGWTokenLengthRouteRule struct {
	// <p>token 长度下界，闭区间；0 合法</p>
	MinTokenLength *int64 `json:"MinTokenLength,omitnil,omitempty" name:"MinTokenLength"`

	// <p>token 长度上界，闭区间</p>
	MaxTokenLength *int64 `json:"MaxTokenLength,omitnil,omitempty" name:"MaxTokenLength"`

	// <p>命中该分段后执行的二级路由</p>
	Target *AIGWLLMModelServiceSubRoute `json:"Target,omitnil,omitempty" name:"Target"`
}

type APIKeyValidity struct {
	// <p>有效期模式：Permanent（永久）、Date（指定日期）、Duration（相对期限）。必填，区分大小写。</p>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>Mode=Date 时必填，格式 YYYY-MM-DD；按 TimeZone 当日最后一个有效整数秒计算。不允许其他模式携带，最终到期不得超过五个自然年。</p>
	Date *string `json:"Date,omitnil,omitempty" name:"Date"`

	// <p>Mode=Duration 时必填，正整数；Unit=Day 时最大 1827、Month 时最大 60、Year 时最大 5，且最终到期不得超过五个自然年。其他模式禁止携带。</p>
	Amount *int64 `json:"Amount,omitnil,omitempty" name:"Amount"`

	// <p>Mode=Duration 时必填，枚举 Day、Month、Year。其他模式禁止携带。</p>
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`

	// <p>Mode=Date 或 Duration 时必填，IANA 时区，例如 Asia/Shanghai；不接受空值或 Local。Permanent 模式禁止携带。</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>到期前提醒天数。有限期省略时默认 [30,7,1]；最多 10 个不重复的整数，范围 1–1827，按降序保存。关闭提醒请显式设置 DisableReminder=true。后端兼容空数组关闭提醒，但云 API 转发可能省略空数组，不能仅依赖 [] 表达关闭意图。Permanent 仅允许空提醒配置。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReminderDays []*int64 `json:"ReminderDays,omitnil,omitempty" name:"ReminderDays"`

	// <p>是否关闭临期提醒。true 时将提醒天数清空；须省略 ReminderDays 或传空数组，不允许与非空 ReminderDays 同时设置。false 或省略时沿用 ReminderDays 规则，有限期未传 ReminderDays 默认 [30,7,1]。本字段不修改密钥的有效期、启停状态或明文展示次数。</p>
	DisableReminder *bool `json:"DisableReminder,omitnil,omitempty" name:"DisableReminder"`
}

type AccurateQpsThreshold struct {
	// 全局配置ID
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`

	// qps阈值控制维度,包含:second、minute、hour、day、month、year
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerGroupAuthRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>授权资源类型。</p><p>枚举值：</p><ul><li>ModelAPI：模型 API</li><li>MCPServer：MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>对应资源的 ID。</p><ul><li>ResourceType=ModelAPI 时是模型 API ID</li><li>ResourceType=MCPServer 时是 MCP Server ID</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者组 ID 列表（每个 ID 以 cg- 开头），长度 1-10。</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`

	// <p>AI网关模型可用范围</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

type AddCloudNativeAPIGatewayConsumerGroupAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>授权资源类型。</p><p>枚举值：</p><ul><li>ModelAPI：模型 API</li><li>MCPServer：MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>对应资源的 ID。</p><ul><li>ResourceType=ModelAPI 时是模型 API ID</li><li>ResourceType=MCPServer 时是 MCP Server ID</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者组 ID 列表（每个 ID 以 cg- 开头），长度 1-10。</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`

	// <p>AI网关模型可用范围</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

func (r *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerGroupAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "ConsumerGroupIds")
	delete(f, "ModelScopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayConsumerGroupAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerGroupAuthResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayConsumerGroupAuthResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayConsumerGroupAuthResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayConsumerGroupAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerGroupAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerInGroupRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者 ID 列表，长度 1-10。</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

type AddCloudNativeAPIGatewayConsumerInGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者 ID 列表，长度 1-10。</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

func (r *AddCloudNativeAPIGatewayConsumerInGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerInGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "ConsumerIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayConsumerInGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerInGroupResponseParams struct {
	// <p>是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayConsumerInGroupResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayConsumerInGroupResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayConsumerInGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayConsumerInGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type AgentSkill struct {
	// <p>agentID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>skill名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>样例</p>
	Examples []*string `json:"Examples,omitnil,omitempty" name:"Examples"`

	// <p>输入模式</p>
	InputModes []*string `json:"InputModes,omitnil,omitempty" name:"InputModes"`

	// <p>输出模式</p>
	OutputModes []*string `json:"OutputModes,omitnil,omitempty" name:"OutputModes"`

	// <p>版本</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`
}

type ApolloEnvParam struct {
	// 环境名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 环境内引擎的节点规格 ID
	// -1C2G
	// -2C4G
	// 兼容原spec-xxxxxx形式的规格ID
	EngineResourceSpec *string `json:"EngineResourceSpec,omitnil,omitempty" name:"EngineResourceSpec"`

	// 环境内引擎的节点数量
	EngineNodeNum *int64 `json:"EngineNodeNum,omitnil,omitempty" name:"EngineNodeNum"`

	// 配置存储空间大小，以GB为单位
	StorageCapacity *int64 `json:"StorageCapacity,omitnil,omitempty" name:"StorageCapacity"`

	// VPC ID。在 VPC 的子网内分配一个 IP 作为 ConfigServer 的访问地址
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网 ID。在 VPC 的子网内分配一个 IP 作为 ConfigServer 的访问地址
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 环境描述
	EnvDesc *string `json:"EnvDesc,omitnil,omitempty" name:"EnvDesc"`
}

type Argument struct {
	// 类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// key值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 匹配条件参数
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *ArgumentValue `json:"Value,omitnil,omitempty" name:"Value"`
}

type ArgumentValue struct {
	// 表达式类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 匹配值
	// 注意：此字段可能返回 null，表示取不到有效值。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 值类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`
}

type AutoScalerBehavior struct {
	// 扩容行为配置
	ScaleUp *AutoScalerRules `json:"ScaleUp,omitnil,omitempty" name:"ScaleUp"`

	// 缩容行为配置
	ScaleDown *AutoScalerRules `json:"ScaleDown,omitnil,omitempty" name:"ScaleDown"`
}

type AutoScalerPolicy struct {
	// 类型，Pods
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 数量
	Value *int64 `json:"Value,omitnil,omitempty" name:"Value"`

	// 扩容周期
	PeriodSeconds *int64 `json:"PeriodSeconds,omitnil,omitempty" name:"PeriodSeconds"`
}

type AutoScalerRules struct {
	// 稳定窗口时间，扩容时默认0，缩容时默认300
	StabilizationWindowSeconds *int64 `json:"StabilizationWindowSeconds,omitnil,omitempty" name:"StabilizationWindowSeconds"`

	// 选择策略依据
	SelectPolicy *string `json:"SelectPolicy,omitnil,omitempty" name:"SelectPolicy"`

	// 扩缩容策略
	Policies []*AutoScalerPolicy `json:"Policies,omitnil,omitempty" name:"Policies"`
}

type AutoSecretKey struct {
	// <p>密钥名称，2-60 字符。</p><p>字符集与「密钥管理-新建密钥」一致（中英文、数字、下划线、短横线），禁止 -share 后缀，同网关内不可重名。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>密钥描述。长度 ≤ 200，可为空。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>消费者私有 API Key 有效期配置，仅网关版本 &gt;= 3.9.9 支持。省略时默认 90 天、Asia/Shanghai（可受服务端策略限制）；旧版本省略仍为永久，显式传入则拒绝。不可为 null；不接受客户端过期时间戳。</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

type BetaLabel struct {
	// <p>键</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>值</p>
	Value *BetaLabelMatchString `json:"Value,omitnil,omitempty" name:"Value"`
}

type BetaLabelMatchString struct {
	// <p>类型</p><p>枚举值：</p><ul><li>EXAT： 精确匹配</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>值类型</p><p>枚举值：</p><ul><li>TEXT： 文本</li></ul>
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`
}

// Predefined struct for user
type BindAutoScalerResourceStrategyToGroupsRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 网关分组ID列表
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type BindAutoScalerResourceStrategyToGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 网关分组ID列表
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

func (r *BindAutoScalerResourceStrategyToGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindAutoScalerResourceStrategyToGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	delete(f, "GroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindAutoScalerResourceStrategyToGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindAutoScalerResourceStrategyToGroupsResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindAutoScalerResourceStrategyToGroupsResponse struct {
	*tchttp.BaseResponse
	Response *BindAutoScalerResourceStrategyToGroupsResponseParams `json:"Response"`
}

func (r *BindAutoScalerResourceStrategyToGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindAutoScalerResourceStrategyToGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type BoundK8SInfo struct {
	// 绑定的kubernetes集群ID
	BoundClusterId *string `json:"BoundClusterId,omitnil,omitempty" name:"BoundClusterId"`

	// 绑定的kubernetes的集群类型，分tke和eks两种
	BoundClusterType *string `json:"BoundClusterType,omitnil,omitempty" name:"BoundClusterType"`

	// 服务同步模式，all为全量同步，demand为按需同步
	SyncMode *string `json:"SyncMode,omitnil,omitempty" name:"SyncMode"`

	// 绑定的kubernetes集群所在地域
	BindRegion *string `json:"BindRegion,omitnil,omitempty" name:"BindRegion"`
}

type CLBMultiRegion struct {
	// 是否启用多可用区
	CLBMultiZoneFlag *bool `json:"CLBMultiZoneFlag,omitnil,omitempty" name:"CLBMultiZoneFlag"`

	// 主可用区信息
	CLBMasterZone *string `json:"CLBMasterZone,omitnil,omitempty" name:"CLBMasterZone"`

	// 备可用区信息
	CLBSlaveZone *string `json:"CLBSlaveZone,omitnil,omitempty" name:"CLBSlaveZone"`
}

type CNAPIGwConsumer struct {
	// <p>消费者 ID。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间 yyyy-MM-dd hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>消费者优先级</p><p>枚举值：</p><ul><li>High： 高优</li><li>Medium： 中优</li><li>Low： 低优</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>消费者分组</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConsumerGroups []*CNAPIGwConsumerGroup `json:"ConsumerGroups,omitnil,omitempty" name:"ConsumerGroups"`

	// <p>同步状态</p><p>枚举值：</p><ul><li>Fail： 失败</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li><li>Consumer： 消费者</li><li>SecretKey： 密钥</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>同步版本</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>消费者展示名称；目录同步对象可与登录名不同。</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>消费者登录名称。</p>
	UserName *string `json:"UserName,omitnil,omitempty" name:"UserName"`

	// <p>目录消费者状态：active / disabled / soft_deleted。保留存量接口原始值，不转换为 AIGW 枚举。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>消费者来源：manual / sync；保留目录隔离和同步对象只读规则。</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>产生该消费者的同步源 ID；手工消费者可为空。</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>对象在外部目录中的稳定标识；手工消费者可为空。</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>模型可用范围</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>生效的模型 + 供应商明细</p>
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`

	// <p>从消费者组继承的模型范围</p>
	ConsumerInheritModelScope *AIGWConsumerModelScope `json:"ConsumerInheritModelScope,omitnil,omitempty" name:"ConsumerInheritModelScope"`
}

type CNAPIGwConsumerGroup struct {
	// <p>分组id</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>状态Disable/Enable</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间 yyyy-MM-dd hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>绑定的消费者数量</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BindCount *uint64 `json:"BindCount,omitnil,omitempty" name:"BindCount"`

	// <p>同步状态</p><p>枚举值：</p><ul><li>Fail： 失败</li><li>Succes： 成功</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Public： 公共</li><li>Private： 私有</li><li>SourceDeleted： 资源已删除</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>同步版本</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>只读保留的组织部门外部标识，仅 SoftDeleted 对象返回；用于后续删除检查，不在基础信息页面展示。</p>
	ExternalId *string `json:"ExternalId,omitnil,omitempty" name:"ExternalId"`

	// <p>组的模型可用范围</p>
	ModelScope *AIGWModelScope `json:"ModelScope,omitnil,omitempty" name:"ModelScope"`

	// <p>生效的模型 + 供应商明细</p>
	EffectiveAllowedModels []*AIGWAllowedModel `json:"EffectiveAllowedModels,omitnil,omitempty" name:"EffectiveAllowedModels"`
}

type CNAPIGwConsumerGroupList struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 消费者分组信息
	ConsumerGroups []*CNAPIGwConsumerGroup `json:"ConsumerGroups,omitnil,omitempty" name:"ConsumerGroups"`
}

type CNAPIGwConsumerList struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 消费者列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Consumers []*CNAPIGwConsumer `json:"Consumers,omitnil,omitempty" name:"Consumers"`
}

type CNAPIGwCreateCommonResult struct {
	// <p>对应的id 值</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>是否成功</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>数据库来源创建/修改时的连通性复测结果</p>
	Probe *AIGWAISourceProbeInfo `json:"Probe,omitnil,omitempty" name:"Probe"`
}

type CNAPIGwSecretKey struct {
	// <p>绑定数</p>
	BindCount *uint64 `json:"BindCount,omitnil,omitempty" name:"BindCount"`

	// <p>是否可以绑定</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CanBind *bool `json:"CanBind,omitnil,omitempty" name:"CanBind"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>密钥生成方式。</p><p>枚举值：</p><ul><li>System： 系统自动生成</li><li>Custom： 用户自定义</li><li>KMS： 使用 KMS 密钥</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>JWT凭证配置</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS凭证名字</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS凭证版本</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>密钥名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>OAuth凭证配置</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC凭证配置</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>secret key provider方</p><p>枚举值：</p><ul><li>Dify： Dify</li></ul>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>密钥归属资源类型。</p><p>枚举值：</p><ul><li>Consumer： 消费者</li><li>ModelService： 模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>密钥id</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>密钥协议类型。</p>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>密钥明文</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>状态。</p><p>枚举值：</p><ul><li>Enable： 启用</li><li>Disable： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>同步状态</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>来源类型</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>已同步版本</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>AK/SK凭证配置</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM凭证配置</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token凭证配置</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>Basic Auth凭证配置</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>自定义Header凭证配置</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>自定义Query参数凭证配置</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>该消费者密钥绑定的模型密钥列表</p>
	BoundModelSecretKeys []*AIGWSimpleSecretKey `json:"BoundModelSecretKeys,omitnil,omitempty" name:"BoundModelSecretKeys"`

	// <p>绑定了该模型密钥的消费者密钥列表</p>
	BoundConsumerSecretKeys []*AIGWSimpleSecretKey `json:"BoundConsumerSecretKeys,omitnil,omitempty" name:"BoundConsumerSecretKeys"`

	// <p>可选返回字段，仅 IncludeCreationInfo=true 且 ResourceType=Consumer 时存在。凭证内容生成方式：System 自动生成、Custom 自定义、KMS。旧 GenerateType=AutoWithConsumer 映射为 System；其他值保持原 GenerateType，未知值由前端显示“未知”。不改写原 GenerateType。</p>
	CredentialGenerateType *string `json:"CredentialGenerateType,omitnil,omitempty" name:"CredentialGenerateType"`

	// <p>可选返回字段，仅 IncludeCreationInfo=true 且 ResourceType=Consumer 时存在。创建来源：Manual 手动新建、AutoWithConsumer 随消费者自动新建、Batch 批量新建。按持久化 BatchId 和原 GenerateType 判定，不按名称前缀猜测。</p>
	CreationSource *string `json:"CreationSource,omitnil,omitempty" name:"CreationSource"`

	// <p>可选返回字段，仅 IncludeCreationInfo=true 且 ResourceType=Consumer 时存在。批量创建填原批次 ID，非批量为空字符串。来源关联随密钥保留，不因批次结果过期而消失；此字段不表示批次结果或明文仍可读取。</p>
	BatchId *string `json:"BatchId,omitnil,omitempty" name:"BatchId"`

	// <p>最后一个有效整数秒，UTC RFC3339；其后一秒起到期。永久或不适用时为空字符串。</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>到期日，按 ExpireTimeZone 返回 YYYY-MM-DD；永久或不适用时为空字符串。</p>
	ExpireDate *string `json:"ExpireDate,omitnil,omitempty" name:"ExpireDate"`

	// <p>到期时间的 IANA 时区，如 Asia/Shanghai；永久或不适用时为空字符串。</p>
	ExpireTimeZone *string `json:"ExpireTimeZone,omitnil,omitempty" name:"ExpireTimeZone"`

	// <p>到期前提醒天数，降序排列；无提醒、永久或不适用时为空数组。</p>
	ReminderDays []*int64 `json:"ReminderDays,omitnil,omitempty" name:"ReminderDays"`

	// <p>有效期乐观锁版本，修改时作为 ExpectedExpireVersion 传回；不适用时为 0。</p>
	ExpireVersion *int64 `json:"ExpireVersion,omitnil,omitempty" name:"ExpireVersion"`

	// <p>有效期状态：NotApplicable、Permanent、Valid、ExpiringSoon、Expired；ExpiringSoon 表示剩余有效期不超过 7 天。</p>
	ExpirationStatus *string `json:"ExpirationStatus,omitnil,omitempty" name:"ExpirationStatus"`

	// <p>有效期配置同步状态：NotApplicable、Pending、CPApplied、Failed。CPApplied 表示控制面应用完成，不代表全部数据面已确认。</p>
	ExpirationSyncStatus *string `json:"ExpirationSyncStatus,omitnil,omitempty" name:"ExpirationSyncStatus"`

	// <p>禁用原因：空字符串、Manual、Expired、Unknown。</p>
	DisableReason *string `json:"DisableReason,omitnil,omitempty" name:"DisableReason"`

	// <p>恢复启用时间，UTC RFC3339；无记录或不适用时为空字符串。</p>
	RecoveryTime *string `json:"RecoveryTime,omitnil,omitempty" name:"RecoveryTime"`

	// <p>是否允许通过专用查看接口读取 API Key 明文；综合密钥状态、到期状态与当前调用方权限判断。</p>
	CanRevealSecretValue *bool `json:"CanRevealSecretValue,omitnil,omitempty" name:"CanRevealSecretValue"`
}

type CNAPIGwSecretKeyList struct {
	// <p>密钥列表</p>
	SecretKeys []*CNAPIGwSecretKey `json:"SecretKeys,omitnil,omitempty" name:"SecretKeys"`

	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>当前可见且启用的、7 天内到期的消费者私有 API Key 数量；按基础筛选统计，不受分页及 ExpirationStatus 筛选影响。不适用时为 0。</p>
	ExpiringSoonCount *int64 `json:"ExpiringSoonCount,omitnil,omitempty" name:"ExpiringSoonCount"`
}

type CanaryPriorityRule struct {
	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 灰度规则配置
	CanaryRule *CloudNativeAPIGatewayCanaryRule `json:"CanaryRule,omitnil,omitempty" name:"CanaryRule"`
}

type CertificateInfo struct {
	// 唯一id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

// Predefined struct for user
type CloseWafProtectionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 当资源类型 Type 是 Service 或 Route 的时候，传入的服务或路由的列表
	List []*string `json:"List,omitnil,omitempty" name:"List"`
}

type CloseWafProtectionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 当资源类型 Type 是 Service 或 Route 的时候，传入的服务或路由的列表
	List []*string `json:"List,omitnil,omitempty" name:"List"`
}

func (r *CloseWafProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseWafProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Type")
	delete(f, "List")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CloseWafProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CloseWafProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CloseWafProtectionResponse struct {
	*tchttp.BaseResponse
	Response *CloseWafProtectionResponseParams `json:"Response"`
}

func (r *CloseWafProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CloseWafProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CloudAPIGatewayCanaryRuleList struct {
	// 灰度规则
	CanaryRuleList []*CloudNativeAPIGatewayCanaryRule `json:"CanaryRuleList,omitnil,omitempty" name:"CanaryRuleList"`

	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CloudNativeAPIGatewayBalancedService struct {
	// 服务 ID，作为入参时，必填
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// 服务名称，作为入参时，无意义
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// Upstream 名称，作为入参时，无意义
	UpstreamName *string `json:"UpstreamName,omitnil,omitempty" name:"UpstreamName"`

	// 百分比，10 即 10%，范围0-100
	Percent *float64 `json:"Percent,omitnil,omitempty" name:"Percent"`
}

type CloudNativeAPIGatewayCanaryRule struct {
	// 优先级，值范围为 0 到 100；值越大，优先级越高；不同规则间优先级不可重复
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 是否启用规则
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 参数匹配条件
	ConditionList []*CloudNativeAPIGatewayCanaryRuleCondition `json:"ConditionList,omitnil,omitempty" name:"ConditionList"`

	// 服务的流量百分比配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	BalancedServiceList []*CloudNativeAPIGatewayBalancedService `json:"BalancedServiceList,omitnil,omitempty" name:"BalancedServiceList"`

	// 归属服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 归属服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 灰度规则类别
	// Standard｜Lane
	RuleType *string `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// 全链路灰度策略多个条件之间的匹配方式，与AND，或OR
	MatchType *string `json:"MatchType,omitnil,omitempty" name:"MatchType"`

	// 泳道组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 泳道组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 泳道ID
	LaneId *string `json:"LaneId,omitnil,omitempty" name:"LaneId"`

	// 泳道名称
	LaneName *string `json:"LaneName,omitnil,omitempty" name:"LaneName"`

	// 泳道匹配规则：严格STRICT｜宽松PERMISSIVE
	MatchMode *string `json:"MatchMode,omitnil,omitempty" name:"MatchMode"`

	// 泳道标签
	LaneTag *string `json:"LaneTag,omitnil,omitempty" name:"LaneTag"`
}

type CloudNativeAPIGatewayCanaryRuleCondition struct {
	// 条件类型，支持 path, method, query, header, cookie, body 和 system。
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 参数名
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 操作符，支持 "le", "eq", "lt", "ne", "ge", "gt", "regex", "exists", "in", "not in",  "prefix" ,"exact", "regex" 等
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 目标参数值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// 分隔符，当 Operator 为 in 或者 not in 时生效。支持值为英文逗号，英文分号，空格，换行符。
	Delimiter *string `json:"Delimiter,omitnil,omitempty" name:"Delimiter"`

	// 网关全局配置 Id
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`

	// 网关全局配置名称
	GlobalConfigName *string `json:"GlobalConfigName,omitnil,omitempty" name:"GlobalConfigName"`
}

type CloudNativeAPIGatewayConfig struct {
	// <p>控制台类型。</p>
	ConsoleType *string `json:"ConsoleType,omitnil,omitempty" name:"ConsoleType"`

	// <p>HTTP链接地址。</p>
	HttpUrl *string `json:"HttpUrl,omitnil,omitempty" name:"HttpUrl"`

	// <p>HTTPS链接地址。</p>
	HttpsUrl *string `json:"HttpsUrl,omitnil,omitempty" name:"HttpsUrl"`

	// <p>网络类型, Open|Internal。</p>
	NetType *string `json:"NetType,omitnil,omitempty" name:"NetType"`

	// <p>管理员用户名。</p>
	AdminUser *string `json:"AdminUser,omitnil,omitempty" name:"AdminUser"`

	// <p>管理员密码。</p>
	AdminPassword *string `json:"AdminPassword,omitnil,omitempty" name:"AdminPassword"`

	// <p>网络状态, Open|Closed|Updating</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>网络访问策略</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessControl *NetworkAccessControl `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>内网子网 ID</p>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>内网VPC ID</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>负载均衡的描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>负载均衡的规格类型</p>
	SlaType *string `json:"SlaType,omitnil,omitempty" name:"SlaType"`

	// <p>clb规格名称</p>
	SlaName *string `json:"SlaName,omitnil,omitempty" name:"SlaName"`

	// <p>clb vip</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>带宽</p>
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>是否多可用区</p>
	MultiZoneFlag *bool `json:"MultiZoneFlag,omitnil,omitempty" name:"MultiZoneFlag"`

	// <p>主可用区</p>
	MasterZoneId *string `json:"MasterZoneId,omitnil,omitempty" name:"MasterZoneId"`

	// <p>备可用区</p>
	SlaveZoneId *string `json:"SlaveZoneId,omitnil,omitempty" name:"SlaveZoneId"`

	// <p>主可用区名称</p>
	MasterZoneName *string `json:"MasterZoneName,omitnil,omitempty" name:"MasterZoneName"`

	// <p>备可用区名称</p>
	SlaveZoneName *string `json:"SlaveZoneName,omitnil,omitempty" name:"SlaveZoneName"`

	// <p>网络 id</p>
	NetworkId *string `json:"NetworkId,omitnil,omitempty" name:"NetworkId"`

	// <p>是否为新 ipv6 CLB</p>
	IPV6FullChain *bool `json:"IPV6FullChain,omitnil,omitempty" name:"IPV6FullChain"`

	// <p>负载均衡个性化配置内容</p>
	CustomizedConfigContent *string `json:"CustomizedConfigContent,omitnil,omitempty" name:"CustomizedConfigContent"`

	// <p>是否开启了HTTPS强制跳转</p>
	ForceHTTPSRedirect *bool `json:"ForceHTTPSRedirect,omitnil,omitempty" name:"ForceHTTPSRedirect"`

	// <p>HTTPS强制跳转任务的状态</p><p>枚举值：</p><ul><li>Finished： 任务完成</li><li>Updating： 任务更新中</li><li>Failed： 任务失败</li></ul>
	ForceHTTPSRedirectTaskStatus *string `json:"ForceHTTPSRedirectTaskStatus,omitnil,omitempty" name:"ForceHTTPSRedirectTaskStatus"`

	// <p>能否配置HTTPS强制跳转</p>
	ForceHTTPSRedirectConfigurable *bool `json:"ForceHTTPSRedirectConfigurable,omitnil,omitempty" name:"ForceHTTPSRedirectConfigurable"`

	// <p>云防火墙终端节点 ID，空表示未绑定。只在公网 IPv4 上回显 ACL，不查询 CLB。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CloudFirewallEndPointId *string `json:"CloudFirewallEndPointId,omitnil,omitempty" name:"CloudFirewallEndPointId"`

	// <p>云防火墙终端节点服务 ID，空表示未绑定。只在公网 IPv4 上回显 ACL，不查询 CLB。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CloudFirewallEndPointServiceId *string `json:"CloudFirewallEndPointServiceId,omitnil,omitempty" name:"CloudFirewallEndPointServiceId"`

	// <p>内网 CLB 类型：L4 / L7（ResolveAclLoadBalancerType 权威口径）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LoadBalancerType *string `json:"LoadBalancerType,omitnil,omitempty" name:"LoadBalancerType"`

	// <p>是否可切换类型（云梯=false、状态非 Open=false）</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	LoadBalancerTypeEditable *bool `json:"LoadBalancerTypeEditable,omitnil,omitempty" name:"LoadBalancerTypeEditable"`
}

type CloudNativeAPIGatewayLLMModelAPI struct {
	// <p>模型 API ID。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>AI 网关 LLM 模型 API 的唯一标识名称，格式规则：2-50 字符，支持英文、数字、下划线。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>选择业务场景,xa0 选项：Chat（聊天）。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>业务场景对应的请求协议，选项：OpenAI（目前只支持 OpenAI）。</p>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>路由列表</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>为API设置统一的前缀，格式：以/开头，支持字母、数字、短横线。</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>路径简化，<br>启用时：客户端请求路径 → 移除Base Path → 后端接收简洁路径<br>禁用时：客户端请求路径 → 完整传递给后端。</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>模型 API 的相关描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型服务Id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>模型服务名称</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>模型服务路由策略（是指如何路由到模型服务）</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>HTTP 请求头匹配规则，用于按请求头路由到不同模型服务。</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>是否开启跨服务fallback</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>跨服务fallback配置详情</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>是否展示模型API</p>
	DescribeCloudNativeAPIGatewayLLMModelAPI *bool `json:"DescribeCloudNativeAPIGatewayLLMModelAPI,omitnil,omitempty" name:"DescribeCloudNativeAPIGatewayLLMModelAPI"`

	// <p>标签</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>日志显示相关开关</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>日志脱敏规则</p>
	LogDesensitizeConfig *AIGWLogDesensitizeConfig `json:"LogDesensitizeConfig,omitnil,omitempty" name:"LogDesensitizeConfig"`

	// <p>转发脱敏规则</p>
	ForwardDesensitizeConfig *AIGWForwardDesensitizeConfig `json:"ForwardDesensitizeConfig,omitnil,omitempty" name:"ForwardDesensitizeConfig"`

	// <p>rerank documents 上限</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// <p>敏感词路由配置</p>
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>消费者组模型范围</p>
	ConsumerGroupModelScopes []*AIGWAuthModelScopeItem `json:"ConsumerGroupModelScopes,omitnil,omitempty" name:"ConsumerGroupModelScopes"`

	// <p>消费者继承的模型范围</p>
	ConsumerInheritModelScope *AIGWConsumerModelScope `json:"ConsumerInheritModelScope,omitnil,omitempty" name:"ConsumerInheritModelScope"`

	// <p>消费者密钥模型范围</p>
	SecretKeyModelScopes []*AIGWAuthModelScopeItem `json:"SecretKeyModelScopes,omitnil,omitempty" name:"SecretKeyModelScopes"`

	// <p>模型API是否支持Playground调试</p>
	PlaygroundAvailable *bool `json:"PlaygroundAvailable,omitnil,omitempty" name:"PlaygroundAvailable"`

	// <p>请求优先级配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>消费者模型范围</p>
	ConsumerDirectModelScopes []*AIGWAuthModelScopeItem `json:"ConsumerDirectModelScopes,omitnil,omitempty" name:"ConsumerDirectModelScopes"`

	// <p>模型 API 当前配置的入口模型名路由规则，根据请求体顶层 model 字段匹配 ModelNames 中的名称或别名；未配置时不启用该入口路由规则。</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>单模型 API 当前配置的顶层标准模型名称，仅适用于其关联的 TIONE 模型服务；为空表示未配置。多模型场景的标准模型名称在各路由或降级条目中返回。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CloudNativeAPIGatewayLLMModelFallbackRule struct {
	// 备选模型，主模型不可用时将依次按顺序尝试。
	FallbackModels []*string `json:"FallbackModels,omitnil,omitempty" name:"FallbackModels"`
}

type CloudNativeAPIGatewayLLMModelParamCheckInfo struct {
	// 允许的模型列表。
	AllowModelList []*string `json:"AllowModelList,omitnil,omitempty" name:"AllowModelList"`

	// 模型参数校验失败时的处理策略，选项：Return404（返回404）、FallBackToDefaultModel（使用默认模型降级）。
	ModelValidationFailureStrategy *string `json:"ModelValidationFailureStrategy,omitnil,omitempty" name:"ModelValidationFailureStrategy"`
}

type CloudNativeAPIGatewayLLMModelService struct {
	// <p>模型服务 ID。</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型服务名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间。</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>服务类型，目前只支持xa0LLMService。</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>选择模型提供商, 选项：OpenAI、Anthropic、Azure OpenAI、自定义HTTP。</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API协议标准，根据供应商动态变化：OpenAI→OpenAI/v1，Anthropic→Anthropic/v1等</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>自定义的模型请求 URL。</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>模型选择方式，选项：Specify（指定模型）、PassThrough（透传请求模型）。</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>默认模型，模型选择方式为 Specify 时必填。</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>开启模型降级，模型选择方式为 Specify 时必填。</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>可以配置备用模型规则，EnableSpecifyModelFallbackxa0为 true 时必填。</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>开启模型参数校验，是否校验客户端传递的 model 参数,xa0模型选择方式为 PassThrough 时必填。</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>模型检验信息，EnableModelParamCheckxa0为 true 时必填。</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>连接超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数</p><p>取值范围：[0, 5]</p><p>单位：次</p><p>默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式</p><p>枚举值：</p><ul><li>FixedPath： 固定路径</li><li>AutoConcat： 自动拼接</li></ul>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>配额限制</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags *string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>绑定的模型服务秘钥</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>模型改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>服务来源</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务名称</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>命名空间</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>扩展参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>模型自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>是否开启密钥轮转</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>密钥轮转周期</p><p>单位：天</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>外部服务来源ID</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>负载均衡配置。</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>是否可以发布到广场</p>
	CanPublish *bool `json:"CanPublish,omitnil,omitempty" name:"CanPublish"`

	// <p>发布状态</p><p>枚举值：</p><ul><li>Unpublished： 未发布</li><li>Published： 已发布</li></ul>
	PublishStatus *string `json:"PublishStatus,omitnil,omitempty" name:"PublishStatus"`

	// <p>同步状态</p><p>枚举值：</p><ul><li>Success： 成功</li><li>Fail： 失败</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Public： 公共</li><li>Private： 私有</li><li>SourceDeleted： 资源删除</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>同步版本</p>
	SyncedVersion *string `json:"SyncedVersion,omitnil,omitempty" name:"SyncedVersion"`

	// <p>模型服务状态</p><p>枚举值：</p><ul><li>Online：  已上线</li><li>Offline： 已下线</li><li>Error： 健康检查异常</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	HealthCheck *AIGWLLMHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`

	// <p>智能负载均衡配置。</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`
}

type CloudNativeAPIGatewayLLMModelServiceRoute struct {
	// <p>生效的路由策略，数组中必须恰好填写一项。顶层支持 Weighted（权重）、ModelName（模型名称）、IntentRoute（意图识别）、LatencyPriority（延迟优先）、TokenLengthRoute（Token 长度）、CacheAwareRoute（缓存感知）和 Auto（智能路由）。TokenLengthRoute 的二级目标支持 ModelService（固定模型服务）、Weighted 和 LatencyPriority。选择 Auto 时须填写 AutoRouteConfig，网关版本须为 3.9.9 或更高并支持智能路由。开启 AUTO 智能压缩时，场景须为文本生成（Chat）。</p>
	SelectedTypes []*string `json:"SelectedTypes,omitnil,omitempty" name:"SelectedTypes"`

	// <p>权重路由配置，最多10个</p>
	WeightedConfig []*CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy `json:"WeightedConfig,omitnil,omitempty" name:"WeightedConfig"`

	// <p>模型名称路由配置，最多10个</p>
	ModelNameConfig []*CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy `json:"ModelNameConfig,omitnil,omitempty" name:"ModelNameConfig"`

	// <p>意图识别</p>
	IntentRouteConfig *AIGWIntentRoute `json:"IntentRouteConfig,omitnil,omitempty" name:"IntentRouteConfig"`

	// <p>延迟路由</p>
	LatencyPriorityConfig *AIGWLatencyPriorityConfig `json:"LatencyPriorityConfig,omitnil,omitempty" name:"LatencyPriorityConfig"`

	// <p>前缀缓存感知路由</p>
	CacheAwareRouteConfig *AIGWCacheAwareRouteConfig `json:"CacheAwareRouteConfig,omitnil,omitempty" name:"CacheAwareRouteConfig"`

	// <p>token 长度路</p>
	TokenLengthRouteConfig *AIGWTokenLengthRoute `json:"TokenLengthRouteConfig,omitnil,omitempty" name:"TokenLengthRouteConfig"`

	// <p>路由会话亲和配置</p>
	RouteSessionAffinityConfig *AIGWRouteSessionAffinityConfig `json:"RouteSessionAffinityConfig,omitnil,omitempty" name:"RouteSessionAffinityConfig"`

	// <p>AUTO 智能路由配置。SelectedTypes 为 Auto 时必填。</p>
	AutoRouteConfig *AIGWAutoRouteConfig `json:"AutoRouteConfig,omitnil,omitempty" name:"AutoRouteConfig"`

	// <p>模型名称匹配是否忽略大小写。开启后按 ModelName 路由时，请求模型名与 MatchModelName 规则比较不区分大小写。仅网关版本 &gt;= 3.9.9 支持，低版本返回该字段为 null。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CaseInsensitive *bool `json:"CaseInsensitive,omitnil,omitempty" name:"CaseInsensitive"`
}

type CloudNativeAPIGatewayLLMModelServiceRouteModelNameStrategy struct {
	// <p>模型服务id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>匹配模型服务</p>
	MatchModelName *string `json:"MatchModelName,omitnil,omitempty" name:"MatchModelName"`

	// <p>重写模型</p>
	RewriteModelName *string `json:"RewriteModelName,omitnil,omitempty" name:"RewriteModelName"`

	// <p>当前模型名称匹配路由条目中 ModelServiceId 对应的标准模型名称；为空表示未配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CloudNativeAPIGatewayLLMModelServiceRouteWeightedStrategy struct {
	// <p>模型服务id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>权重值</p>
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>当前权重路由条目中 ModelServiceId 对应的标准模型名称；为空表示未配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CloudNativeAPIGatewayNode struct {
	// 云原生网关节点 id
	NodeId *string `json:"NodeId,omitnil,omitempty" name:"NodeId"`

	// 节点 ip
	NodeIp *string `json:"NodeIp,omitnil,omitempty" name:"NodeIp"`

	// Zone id
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// Zone
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组名
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 节点权重
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 是否默认权重
	IsDefaultWeight *bool `json:"IsDefaultWeight,omitnil,omitempty" name:"IsDefaultWeight"`

	// 节点类型
	NodeType *string `json:"NodeType,omitnil,omitempty" name:"NodeType"`
}

type CloudNativeAPIGatewayNodeConfig struct {
	// 节点配置, 1c2g|2c4g|4c8g|8c16g。
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// 节点数量，2-9。
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`
}

type CloudNativeAPIGatewayRateLimitDetail struct {
	// 插件启用状态
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// qps阈值
	QpsThresholds []*QpsThreshold `json:"QpsThresholds,omitnil,omitempty" name:"QpsThresholds"`

	// 需要进行流量控制的请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 需要进行流量控制的请求头Key
	Header *string `json:"Header,omitnil,omitempty" name:"Header"`

	// 限流依据
	// ip service consumer credential path header
	LimitBy *string `json:"LimitBy,omitnil,omitempty" name:"LimitBy"`

	// 外部redis配置
	ExternalRedis *ExternalRedis `json:"ExternalRedis,omitnil,omitempty" name:"ExternalRedis"`

	// 全局配置中的redis配置
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`

	// 计数器策略 
	// local 单机
	// redis  默认redis
	// external_redis 外部redis
	Policy *string `json:"Policy,omitnil,omitempty" name:"Policy"`

	// 响应配置，响应策略为text
	RateLimitResponse *RateLimitResponse `json:"RateLimitResponse,omitnil,omitempty" name:"RateLimitResponse"`

	// 请求转发地址
	RateLimitResponseUrl *string `json:"RateLimitResponseUrl,omitnil,omitempty" name:"RateLimitResponseUrl"`

	// 响应策略
	// url请求转发
	// text 响应配置
	// default 直接返回
	ResponseType *string `json:"ResponseType,omitnil,omitempty" name:"ResponseType"`

	// 是否隐藏限流客户端响应头
	HideClientHeaders *bool `json:"HideClientHeaders,omitnil,omitempty" name:"HideClientHeaders"`

	// 排队时间
	LineUpTime *int64 `json:"LineUpTime,omitnil,omitempty" name:"LineUpTime"`

	// 是否开启请求排队
	IsDelay *bool `json:"IsDelay,omitnil,omitempty" name:"IsDelay"`

	// 基础限流
	// 注意：此字段可能返回 null，表示取不到有效值。
	BasicLimitQpsThresholds []*QpsThreshold `json:"BasicLimitQpsThresholds,omitnil,omitempty" name:"BasicLimitQpsThresholds"`

	// 参数限流的规则
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimitRules []*LimitRule `json:"LimitRules,omitnil,omitempty" name:"LimitRules"`
}

type CloudNativeAPIGatewayStrategy struct {
	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 更新时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 策略描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 弹性伸缩配置
	Config *CloudNativeAPIGatewayStrategyAutoScalerConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 定时伸缩配置
	CronConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronConfig,omitnil,omitempty" name:"CronConfig"`

	// 最大节点数
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: MaxReplicas is deprecated.
	MaxReplicas *uint64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`
}

type CloudNativeAPIGatewayStrategyAutoScalerConfig struct {
	// 最大副本数
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 指标列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Metrics []*CloudNativeAPIGatewayStrategyAutoScalerConfigMetric `json:"Metrics,omitnil,omitempty" name:"Metrics"`

	// 是否开启指标伸缩
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Enabled is deprecated.
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: CreateTime is deprecated.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: ModifyTime is deprecated.
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 弹性策略ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: StrategyId is deprecated.
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 指标配置ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: AutoScalerId is deprecated.
	AutoScalerId *string `json:"AutoScalerId,omitnil,omitempty" name:"AutoScalerId"`

	// 指标伸缩行为配置
	// 注意：此字段可能返回 null，表示取不到有效值。
	Behavior *AutoScalerBehavior `json:"Behavior,omitnil,omitempty" name:"Behavior"`
}

type CloudNativeAPIGatewayStrategyAutoScalerConfigMetric struct {
	// 指标类型
	// - Resource
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 指标资源名称
	// - cpu
	// - memory
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// 指标目标类型，目前只支持百分比Utilization
	TargetType *string `json:"TargetType,omitnil,omitempty" name:"TargetType"`

	// 指标目标值
	TargetValue *int64 `json:"TargetValue,omitnil,omitempty" name:"TargetValue"`
}

type CloudNativeAPIGatewayStrategyBindingGroupInfo struct {
	// 网关分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 节点配置
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// 绑定时间
	BindTime *string `json:"BindTime,omitnil,omitempty" name:"BindTime"`

	// 网关分组名称
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 绑定状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type CloudNativeAPIGatewayStrategyCronScalerConfig struct {
	// 是否开启定时伸缩
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Enabled is deprecated.
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 定时伸缩配置参数列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Params []*CloudNativeAPIGatewayStrategyCronScalerConfigParam `json:"Params,omitnil,omitempty" name:"Params"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: CreateTime is deprecated.
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: ModifyTime is deprecated.
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 弹性策略ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: StrategyId is deprecated.
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`
}

type CloudNativeAPIGatewayStrategyCronScalerConfigParam struct {
	// 定时伸缩周期
	Period *string `json:"Period,omitnil,omitempty" name:"Period"`

	// 定时伸缩开始时间
	StartAt *string `json:"StartAt,omitnil,omitempty" name:"StartAt"`

	// 定时伸缩目标节点数，不超过指标伸缩中定义的最大节点数
	TargetReplicas *int64 `json:"TargetReplicas,omitnil,omitempty" name:"TargetReplicas"`

	// 定时伸缩cron表达式，无需输入
	Crontab *string `json:"Crontab,omitnil,omitempty" name:"Crontab"`
}

type CloudNativeAPIGatewayVpcConfig struct {
	// 私有网络ID。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

type ConfigFile struct {
	// <p>配置文件id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配置文件名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置文件命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>配置文件组</p>
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// <p>配置文件内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>配置文件格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>配置文件注释</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>配置文件状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>配置文件标签数组</p>
	Tags []*ConfigFileTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>配置文件创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>配置文件创建者</p>
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// <p>配置文件修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>配置文件修改者</p>
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`

	// <p>配置文件发布时间</p>
	ReleaseTime *string `json:"ReleaseTime,omitnil,omitempty" name:"ReleaseTime"`

	// <p>配置文件发布者</p>
	ReleaseBy *string `json:"ReleaseBy,omitnil,omitempty" name:"ReleaseBy"`

	// <p>配置文件类型</p>
	ConfigFileSupportedClient *int64 `json:"ConfigFileSupportedClient,omitnil,omitempty" name:"ConfigFileSupportedClient"`

	// <p>配置文件持久化</p>
	ConfigFilePersistent *ConfigFilePersistent `json:"ConfigFilePersistent,omitnil,omitempty" name:"ConfigFilePersistent"`

	// <p>是否开启加密算法</p>
	Encrypted *bool `json:"Encrypted,omitnil,omitempty" name:"Encrypted"`

	// <p>加密算法</p>
	EncryptAlgo *string `json:"EncryptAlgo,omitnil,omitempty" name:"EncryptAlgo"`
}

type ConfigFileGroup struct {
	// 配置文件组id
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// 配置文件组名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 备注
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 创建者
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 修改者
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`

	// 文件数
	FileCount *uint64 `json:"FileCount,omitnil,omitempty" name:"FileCount"`

	// 关联用户，link_users
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// 组id，link_groups
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// remove_link_users
	RemoveUserIds []*string `json:"RemoveUserIds,omitnil,omitempty" name:"RemoveUserIds"`

	// remove_link_groups
	RemoveGroupIds []*string `json:"RemoveGroupIds,omitnil,omitempty" name:"RemoveGroupIds"`

	// 是否可编辑
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// 归属者
	Owner *string `json:"Owner,omitnil,omitempty" name:"Owner"`

	// 部门
	Department *string `json:"Department,omitnil,omitempty" name:"Department"`

	// 业务
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// 配置文件组标签
	ConfigFileGroupTags []*ConfigFileGroupTag `json:"ConfigFileGroupTags,omitnil,omitempty" name:"ConfigFileGroupTags"`
}

type ConfigFileGroupTag struct {
	// key-value 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// key-value 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ConfigFilePersistent struct {
	// 文件编码
	Encoding *string `json:"Encoding,omitnil,omitempty" name:"Encoding"`

	// 文件下发路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 文件后置命令
	PostCmd *string `json:"PostCmd,omitnil,omitempty" name:"PostCmd"`
}

type ConfigFilePublishInfo struct {
	// 发布名称
	ReleaseName *string `json:"ReleaseName,omitnil,omitempty" name:"ReleaseName"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 发布组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 格式
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// 创建者
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// 修改者
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`

	// 标签
	Tags []*ConfigFileTag `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type ConfigFileRelease struct {
	// <p>配置文件发布id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配置文件发布名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置文件发布命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>配置文件发布组</p>
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// <p>配置文件发布文件名称</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>配置文件发布内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>配置文件发布注释</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>配置文件发布Md5</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>配置文件发布版本</p>
	Version *uint64 `json:"Version,omitnil,omitempty" name:"Version"`

	// <p>配置文件发布创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>配置文件发布创建者</p>
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// <p>配置文件发布修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>配置文件发布修改者</p>
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`

	// <p>发布描述</p>
	ReleaseDescription *string `json:"ReleaseDescription,omitnil,omitempty" name:"ReleaseDescription"`

	// <p>是否生效</p>
	Active *bool `json:"Active,omitnil,omitempty" name:"Active"`

	// <p>格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>配置文件ID</p>
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`

	// <p>配置文件类型</p>
	ConfigFileSupportedClient *int64 `json:"ConfigFileSupportedClient,omitnil,omitempty" name:"ConfigFileSupportedClient"`

	// <p>配置文件持久化</p>
	ConfigFilePersistent *ConfigFilePersistent `json:"ConfigFilePersistent,omitnil,omitempty" name:"ConfigFilePersistent"`

	// <p>灰度标签</p>
	BetaLabels []*BetaLabel `json:"BetaLabels,omitnil,omitempty" name:"BetaLabels"`

	// <p>发布类型</p><p>枚举值：</p><ul><li>gary： 灰度发布</li></ul>
	ReleaseType *string `json:"ReleaseType,omitnil,omitempty" name:"ReleaseType"`
}

type ConfigFileReleaseDeletion struct {
	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 发布版本
	ReleaseVersion *string `json:"ReleaseVersion,omitnil,omitempty" name:"ReleaseVersion"`

	// 配置发布ID
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`
}

type ConfigFileReleaseHistory struct {
	// <p>配置文件发布历史记录id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配置文件发布历史名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置文件发布历史命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>配置文件发布历史组</p>
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// <p>配置文件发布历史名称</p>
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// <p>配置文件发布历史内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>配置文件发布历史格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>配置文件发布历史注释</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>配置文件发布历史Md5</p>
	Md5 *string `json:"Md5,omitnil,omitempty" name:"Md5"`

	// <p>配置文件发布历史类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>配置文件发布历史状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>配置文件发布历史标签组</p>
	Tags []*ConfigFileTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>配置文件发布创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>配置文件发布创建者</p>
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// <p>配置文件发布修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>配置文件发布修改者</p>
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`

	// <p>发布描述</p>
	ReleaseDescription *string `json:"ReleaseDescription,omitnil,omitempty" name:"ReleaseDescription"`

	// <p>原因，用于失败时原因展示</p>
	ReleaseReason *string `json:"ReleaseReason,omitnil,omitempty" name:"ReleaseReason"`

	// <p>配置文件类型</p>
	ConfigFileSupportedClient *int64 `json:"ConfigFileSupportedClient,omitnil,omitempty" name:"ConfigFileSupportedClient"`

	// <p>配置文件持久化</p>
	ConfigFilePersistent *ConfigFilePersistent `json:"ConfigFilePersistent,omitnil,omitempty" name:"ConfigFilePersistent"`
}

type ConfigFileTag struct {
	// key-value 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// key-value 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type ConfigFileTemplate struct {
	// <p>配置文件模板id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配置文件模板名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>配置文件模板内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>配置文件模板格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>配置文件模板注释</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>配置文件模板创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>配置文件模板创建者</p>
	CreateBy *string `json:"CreateBy,omitnil,omitempty" name:"CreateBy"`

	// <p>配置文件模板修改时间</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>配置文件模板修改者</p>
	ModifyBy *string `json:"ModifyBy,omitnil,omitempty" name:"ModifyBy"`
}

// Predefined struct for user
type CreateAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略名称，同一网关内唯一，长度 1～64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>审核服务配置</p>
	ServiceConfig *CustomGuardrailServiceConfigInput `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核响应判定配置</p>
	DecisionConfig *CustomGuardrailDecisionConfigInput `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>资源绑定范围，global 或 resource。修改时传入的是新的完整范围，不是增量追加。</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>必填，必须显式选择鉴权类型；无鉴权填写 {"AuthType":"none"}。</p>
	AuthConfig *CustomGuardrailAuthConfigInput `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>必填，Direction、HandleAction、TimeoutMs、FailureMode 四项均须显式填写。</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigInput `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>策略描述，最长 200</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用策略，默认 true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>过滤与采样配置</p>
	FilterConfig *CustomGuardrailFilterConfigInput `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`
}

type CreateAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略名称，同一网关内唯一，长度 1～64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>审核服务配置</p>
	ServiceConfig *CustomGuardrailServiceConfigInput `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核响应判定配置</p>
	DecisionConfig *CustomGuardrailDecisionConfigInput `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>资源绑定范围，global 或 resource。修改时传入的是新的完整范围，不是增量追加。</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>必填，必须显式选择鉴权类型；无鉴权填写 {"AuthType":"none"}。</p>
	AuthConfig *CustomGuardrailAuthConfigInput `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>必填，Direction、HandleAction、TimeoutMs、FailureMode 四项均须显式填写。</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigInput `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>策略描述，最长 200</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用策略，默认 true</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>过滤与采样配置</p>
	FilterConfig *CustomGuardrailFilterConfigInput `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`
}

func (r *CreateAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ServiceConfig")
	delete(f, "DecisionConfig")
	delete(f, "Scope")
	delete(f, "AuthConfig")
	delete(f, "BehaviorConfig")
	delete(f, "Description")
	delete(f, "Enabled")
	delete(f, "FilterConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *CreateAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *CreateAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateAIGWCustomGuardrailPolicyResult struct {
	// <p>本次配置同步是否全部成功。即使云 API 未返回 Response.Error，仍须检查此值、SyncStatus 和 FailedResources。</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>新建策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>本次同步成功的业务资源引用；Modify 返回的不是严格的新增差集。</p>
	AddedResources []*CustomGuardrailResourceRef `json:"AddedResources,omitnil,omitempty" name:"AddedResources"`

	// <p>失败资源及原因；非空表示配置同步仍需处理，不要因 HTTP 200 判定全部成功。</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`

	// <p>同步状态：pending 待同步，synced 已完成本次配置同步，partial 部分失败，failed 失败。需结合 FailedResources/SyncError；synced 不等于已完成所有数据面实例的业务端到端验证。</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`
}

// Predefined struct for user
type CreateAutoScalerResourceStrategyRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标伸缩配置
	Config *CloudNativeAPIGatewayStrategyAutoScalerConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 定时伸缩配置列表
	//
	// Deprecated: CronScalerConfig is deprecated.
	CronScalerConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronScalerConfig,omitnil,omitempty" name:"CronScalerConfig"`

	// 最大节点数
	//
	// Deprecated: MaxReplicas is deprecated.
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 定时伸缩配置
	CronConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronConfig,omitnil,omitempty" name:"CronConfig"`
}

type CreateAutoScalerResourceStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标伸缩配置
	Config *CloudNativeAPIGatewayStrategyAutoScalerConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 定时伸缩配置列表
	CronScalerConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronScalerConfig,omitnil,omitempty" name:"CronScalerConfig"`

	// 最大节点数
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 定时伸缩配置
	CronConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronConfig,omitnil,omitempty" name:"CronConfig"`
}

func (r *CreateAutoScalerResourceStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoScalerResourceStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyName")
	delete(f, "Description")
	delete(f, "Config")
	delete(f, "CronScalerConfig")
	delete(f, "MaxReplicas")
	delete(f, "CronConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAutoScalerResourceStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAutoScalerResourceStrategyResponseParams struct {
	// 是否成功
	//
	// Deprecated: Result is deprecated.
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 策略Id
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAutoScalerResourceStrategyResponse struct {
	*tchttp.BaseResponse
	Response *CreateAutoScalerResourceStrategyResponseParams `json:"Response"`
}

func (r *CreateAutoScalerResourceStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAutoScalerResourceStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayCanaryRuleRequestParams struct {
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 灰度规则配置
	CanaryRule *CloudNativeAPIGatewayCanaryRule `json:"CanaryRule,omitnil,omitempty" name:"CanaryRule"`

	// 灰度规则配置列表，如果配置了此参数，将以此参数为准，忽略CanaryRule参数
	CanaryRuleList []*CloudNativeAPIGatewayCanaryRule `json:"CanaryRuleList,omitnil,omitempty" name:"CanaryRuleList"`
}

type CreateCloudNativeAPIGatewayCanaryRuleRequest struct {
	*tchttp.BaseRequest
	
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 灰度规则配置
	CanaryRule *CloudNativeAPIGatewayCanaryRule `json:"CanaryRule,omitnil,omitempty" name:"CanaryRule"`

	// 灰度规则配置列表，如果配置了此参数，将以此参数为准，忽略CanaryRule参数
	CanaryRuleList []*CloudNativeAPIGatewayCanaryRule `json:"CanaryRuleList,omitnil,omitempty" name:"CanaryRuleList"`
}

func (r *CreateCloudNativeAPIGatewayCanaryRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayCanaryRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceId")
	delete(f, "CanaryRule")
	delete(f, "CanaryRuleList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayCanaryRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayCanaryRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayCanaryRuleResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayCanaryRuleResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayCanaryRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayCanaryRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayCertificateRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ssl平台证书 Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书私钥</p>
	//
	// Deprecated: Key is deprecated.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书pem格式</p>
	//
	// Deprecated: Crt is deprecated.
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`
}

type CreateCloudNativeAPIGatewayCertificateRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>ssl平台证书 Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书私钥</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书pem格式</p>
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`
}

func (r *CreateCloudNativeAPIGatewayCertificateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayCertificateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "CertId")
	delete(f, "BindDomains")
	delete(f, "Name")
	delete(f, "CertType")
	delete(f, "CertUsage")
	delete(f, "Key")
	delete(f, "Crt")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayCertificateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayCertificateResponseParams struct {
	// <p>创建证书结果</p>
	Result *CertificateInfo `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayCertificateResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayCertificateResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayCertificateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayCertificateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>启用状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>消费者组描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>仅 CustomOrganization 使用。1–32 个当前网关自定义父部门 UUID，完整保留多父关系；省略时挂自定义根，空数组非法。不得使用同步部门或未归属组。Legacy 不使用此字段。</p>
	ParentConsumerGroupIds []*string `json:"ParentConsumerGroupIds,omitnil,omitempty" name:"ParentConsumerGroupIds"`
}

type CreateCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>启用状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>消费者组描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>仅 CustomOrganization 使用。1–32 个当前网关自定义父部门 UUID，完整保留多父关系；省略时挂自定义根，空数组非法。不得使用同步部门或未归属组。Legacy 不使用此字段。</p>
	ParentConsumerGroupIds []*string `json:"ParentConsumerGroupIds,omitnil,omitempty" name:"ParentConsumerGroupIds"`
}

func (r *CreateCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "Description")
	delete(f, "OperationSource")
	delete(f, "ParentConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// <p>创建结果。包含成功标识与新建资源 ID。</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级</p><p>枚举值：</p><ul><li>High： 高优</li><li>Medium： 中优</li><li>Low： 低优</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>消费者描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>仅 CustomOrganization 使用 Active 或 Disabled，默认 Active。Legacy 不新增状态行为。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>密钥关联方式，三选一枚举。不传时兼容老逻辑（等价于 None 或 Existing，取决于是否传 SecretKeyId）</p><p>枚举值：</p><ul><li>Existing： 选择已有密钥</li><li>AutoGenerate： 自动生成并关联密钥</li><li>None： 暂不关联密钥</li></ul><p>默认值：None</p>
	SecretBindType *string `json:"SecretBindType,omitnil,omitempty" name:"SecretBindType"`

	// <p>自动生成密钥的参数体。仅当 SecretBindType=&quot;AutoGenerate&quot; 时必填，其他分支禁止携带，否则返回 InvalidParameterValue.CreateError。</p>
	AutoSecretKey *AutoSecretKey `json:"AutoSecretKey,omitnil,omitempty" name:"AutoSecretKey"`
}

type CreateCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级</p><p>枚举值：</p><ul><li>High： 高优</li><li>Medium： 中优</li><li>Low： 低优</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>消费者描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`

	// <p>仅 CustomOrganization 使用 Active 或 Disabled，默认 Active。Legacy 不新增状态行为。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>密钥关联方式，三选一枚举。不传时兼容老逻辑（等价于 None 或 Existing，取决于是否传 SecretKeyId）</p><p>枚举值：</p><ul><li>Existing： 选择已有密钥</li><li>AutoGenerate： 自动生成并关联密钥</li><li>None： 暂不关联密钥</li></ul><p>默认值：None</p>
	SecretBindType *string `json:"SecretBindType,omitnil,omitempty" name:"SecretBindType"`

	// <p>自动生成密钥的参数体。仅当 SecretBindType=&quot;AutoGenerate&quot; 时必填，其他分支禁止携带，否则返回 InvalidParameterValue.CreateError。</p>
	AutoSecretKey *AutoSecretKey `json:"AutoSecretKey,omitnil,omitempty" name:"AutoSecretKey"`
}

func (r *CreateCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Description")
	delete(f, "OperationSource")
	delete(f, "Status")
	delete(f, "SecretBindType")
	delete(f, "AutoSecretKey")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayConsumerResponseParams struct {
	// <p>创建结果。包含成功标识与新建资源 ID。</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API 名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>业务场景。</p><p>枚举值：</p><ul><li>Chat：聊天</li><li>Image：图像（需要网关版本 ≥ 3.9.3）</li></ul>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>请求协议（小写）。当前仅支持：</p><ul><li>openai</li></ul>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>关联的模型服务 ID 列表，长度 1-10。</p><p>注：字段名建议改为 ModelServiceIds，当前保留用于兼容。</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>路由列表，至少 1 条。每条包含 Methods/Paths/Hosts 等 Kong 路由属性。</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>统一前缀路径（可选）。例如 /v1/openai。</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>模型 API 描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 多模型服务路由策略。AUTO 智能压缩通过 AutoRouteConfig.CompressionEnabled 控制；修改路由为整体替换，不传此开关视为关闭智能压缩。
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header 路由匹配规则。当前仅支持 Operator=exact。</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>是否启用跨服务 Fallback。开启后需提供 CrossServiceFallbackConfig。</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>跨服务 Fallback 配置。EnableCrossServiceFallback=true 时必填。</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>标签过滤策略。需要网关版本 ≥ 3.9.4。</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>日志输出配置（请求/响应 payload 落 LLM Log）。需要网关版本 ≥ 3.9.4。</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Rerank场景最大文档数高级配置</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// 敏感信息路由配置。PolicyIds 可选择已启用且生效范围覆盖本模型 API 的内容安全策略，最多 10 个，不得重复。
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>请求优先级调度配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>按请求体顶层 model 字段选择模型 API 的入口路由配置。传入对象即启用，ModelNames 须为非空列表；不传表示不启用。仅用于 Chat 场景下受支持的 POST 路由：openai 协议的 /v1/chat/completions、/v1/responses，或 anthropic 协议的 /v1/messages。公有云要求网关版本不低于 3.9.8，TCS 要求不低于 3.9.6。</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>单模型 API 的顶层标准模型名称。仅当 ListModelServiceId 包含一个模型服务且未配置 ModelServiceRoute 时可设置；多模型场景应在对应路由或降级条目中配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API 名称，最长 60 字符。同一网关下唯一。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>业务场景。</p><p>枚举值：</p><ul><li>Chat：聊天</li><li>Image：图像（需要网关版本 ≥ 3.9.3）</li></ul>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>请求协议（小写）。当前仅支持：</p><ul><li>openai</li></ul>
	RequestProtocol *string `json:"RequestProtocol,omitnil,omitempty" name:"RequestProtocol"`

	// <p>关联的模型服务 ID 列表，长度 1-10。</p><p>注：字段名建议改为 ModelServiceIds，当前保留用于兼容。</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>路由列表，至少 1 条。每条包含 Methods/Paths/Hosts 等 Kong 路由属性。</p>
	RouteList []*DefaultKongRoute `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// <p>统一前缀路径（可选）。例如 /v1/openai。</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>模型 API 描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 多模型服务路由策略。AUTO 智能压缩通过 AutoRouteConfig.CompressionEnabled 控制；修改路由为整体替换，不传此开关视为关闭智能压缩。
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header 路由匹配规则。当前仅支持 Operator=exact。</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>是否启用跨服务 Fallback。开启后需提供 CrossServiceFallbackConfig。</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>跨服务 Fallback 配置。EnableCrossServiceFallback=true 时必填。</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>标签过滤策略。需要网关版本 ≥ 3.9.4。</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>日志输出配置（请求/响应 payload 落 LLM Log）。需要网关版本 ≥ 3.9.4。</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>Rerank场景最大文档数高级配置</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// 敏感信息路由配置。PolicyIds 可选择已启用且生效范围覆盖本模型 API 的内容安全策略，最多 10 个，不得重复。
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>请求优先级调度配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>按请求体顶层 model 字段选择模型 API 的入口路由配置。传入对象即启用，ModelNames 须为非空列表；不传表示不启用。仅用于 Chat 场景下受支持的 POST 路由：openai 协议的 /v1/chat/completions、/v1/responses，或 anthropic 协议的 /v1/messages。公有云要求网关版本不低于 3.9.8，TCS 要求不低于 3.9.6。</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>单模型 API 的顶层标准模型名称。仅当 ListModelServiceId 包含一个模型服务且未配置 ModelServiceRoute 时可设置；多模型场景应在对应路由或降级条目中配置。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "SceneType")
	delete(f, "RequestProtocol")
	delete(f, "ListModelServiceId")
	delete(f, "RouteList")
	delete(f, "BasePath")
	delete(f, "Description")
	delete(f, "ModelServiceRoute")
	delete(f, "MatchHeaders")
	delete(f, "EnableCrossServiceFallback")
	delete(f, "CrossServiceFallbackConfig")
	delete(f, "TagFilter")
	delete(f, "LogConfig")
	delete(f, "MaxDocumentsConfig")
	delete(f, "SensitiveWordRoute")
	delete(f, "PriorityScheduleConfig")
	delete(f, "ModelNameRoute")
	delete(f, "StandardModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>模型 API ID，全局唯一标识。</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务名称，最长60个字符，支持中英文大小写、数字及分隔符（“-”、“_”)，不能以数字和分隔符开头，不能以分隔符结尾。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>服务类型。目前仅支持 LLMService。枚举值：LLMService： 大语言模型服务</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>选择模型提供商, 选项：OpenAI、Anthropic、Azure OpenAI等。</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API协议标准，根据供应商动态变化：OpenAI→OpenAI/v1，Anthropic→Anthropic/v1等</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>模型选择方式，选项：Specify（指定模型）、PassThrough（透传请求模型）。</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>LLM 厂商颁发的认证信息 token 。</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>默认模型，模型选择方式为 Specify 时必填。</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>开启模型降级，模型选择方式为 Specify 时必填。</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>可以配置备用模型规则，EnableSpecifyModelFallbackxa0为 true 时必填。</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>开启模型参数校验，是否校验客户端传递的 model 参数,xa0模型选择方式为 PassThrough 时必填</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>模型检验信息，EnableModelParamCheckxa0为 true 时必填。</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>服务提供商自定义 url</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>连接超时时间取值范围：[1, 3600000]单位：毫秒默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数取值范围：[0, 5]单位：次默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式枚举值：FixedPath： 固定地址AutoConcat： 自动拼接</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>参数改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>模型自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>外部服务来源ID</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>其他参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>密钥轮转开关</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>密钥轮转周期单位：天数</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>来源服务 ID。</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务名称。</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>协议类型，如 OpenAI、Custom。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

type CreateCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务名称，最长60个字符，支持中英文大小写、数字及分隔符（“-”、“_”)，不能以数字和分隔符开头，不能以分隔符结尾。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>服务类型。目前仅支持 LLMService。枚举值：LLMService： 大语言模型服务</p>
	ServiceType *string `json:"ServiceType,omitnil,omitempty" name:"ServiceType"`

	// <p>选择模型提供商, 选项：OpenAI、Anthropic、Azure OpenAI等。</p>
	ModelProvider *string `json:"ModelProvider,omitnil,omitempty" name:"ModelProvider"`

	// <p>API协议标准，根据供应商动态变化：OpenAI→OpenAI/v1，Anthropic→Anthropic/v1等</p>
	ModelProtocol *string `json:"ModelProtocol,omitnil,omitempty" name:"ModelProtocol"`

	// <p>模型选择方式，选项：Specify（指定模型）、PassThrough（透传请求模型）。</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>LLM 厂商颁发的认证信息 token 。</p>
	SecretKeyIds []*string `json:"SecretKeyIds,omitnil,omitempty" name:"SecretKeyIds"`

	// <p>默认模型，模型选择方式为 Specify 时必填。</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>开启模型降级，模型选择方式为 Specify 时必填。</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>可以配置备用模型规则，EnableSpecifyModelFallbackxa0为 true 时必填。</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>开启模型参数校验，是否校验客户端传递的 model 参数,xa0模型选择方式为 PassThrough 时必填</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>模型检验信息，EnableModelParamCheckxa0为 true 时必填。</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>服务提供商自定义 url</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>连接超时时间取值范围：[1, 3600000]单位：毫秒默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数取值范围：[0, 5]单位：次默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式枚举值：FixedPath： 固定地址AutoConcat： 自动拼接</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>sni</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>参数改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>模型自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>外部服务来源ID</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>其他参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>密钥轮转开关</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>密钥轮转周期单位：天数</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>来源服务 ID。</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务名称。</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>协议类型，如 OpenAI、Custom。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ServiceType")
	delete(f, "ModelProvider")
	delete(f, "ModelProtocol")
	delete(f, "ModelSelector")
	delete(f, "SecretKeyIds")
	delete(f, "DefaultModel")
	delete(f, "EnableModelFallback")
	delete(f, "ModelFallbackRule")
	delete(f, "EnableModelParamCheck")
	delete(f, "ModelParamCheckRule")
	delete(f, "Description")
	delete(f, "UpstreamURL")
	delete(f, "ConnectTimeout")
	delete(f, "WriteTimeout")
	delete(f, "ReadTimeout")
	delete(f, "Retries")
	delete(f, "UpstreamUrlMode")
	delete(f, "SNI")
	delete(f, "QuotaLimit")
	delete(f, "Tags")
	delete(f, "ModelRewriteRules")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "ExternalInstanceId")
	delete(f, "ExtParams")
	delete(f, "KeyRotationEnabled")
	delete(f, "KeyRotationPeriodDays")
	delete(f, "SourceId")
	delete(f, "Namespace")
	delete(f, "ServiceName")
	delete(f, "Protocol")
	delete(f, "LoadBalanceConfig")
	delete(f, "SmartBalance")
	delete(f, "LengthLimitConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>是否成功</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// <p>模型服务 ID，全局唯一标识。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayPublicNetworkRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 公网负载均衡配置。
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`
}

type CreateCloudNativeAPIGatewayPublicNetworkRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id。
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 公网负载均衡配置。
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`
}

func (r *CreateCloudNativeAPIGatewayPublicNetworkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayPublicNetworkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "InternetConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayPublicNetworkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayPublicNetworkResponseParams struct {
	// 返回结果
	Result *CreatePublicNetworkResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayPublicNetworkResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayPublicNetworkResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayPublicNetworkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayPublicNetworkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayRequestParams struct {
	// <p>云原生API网关名字, 最多支持60个字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>云原生API网关类型, 目前只支持kong。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>云原生API网关版本。参考值：</p><ul><li>2.4.1</li><li>2.5.1</li></ul>
	GatewayVersion *string `json:"GatewayVersion,omitnil,omitempty" name:"GatewayVersion"`

	// <p>云原生API网关节点配置。</p>
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// <p>云原生API网关vpc配置。</p>
	VpcConfig *CloudNativeAPIGatewayVpcConfig `json:"VpcConfig,omitnil,omitempty" name:"VpcConfig"`

	// <p>云原生API网关描述信息, 最多支持120个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签列表</p>
	Tags []*InstanceTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否开启 CLS 日志。默认值：fasle</p>
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// <p>产品版本</p><p>枚举值：</p><ul><li>STANDARD： 标准版</li><li>PROFESSIONAL： 专业版</li></ul>
	FeatureVersion *string `json:"FeatureVersion,omitnil,omitempty" name:"FeatureVersion"`

	// <p>公网出流量带宽，[1,2048]Mbps</p>
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>实例实际的地域信息，默认值：ap-guangzhou</p>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>ingress Class名称</p>
	IngressClassName *string `json:"IngressClassName,omitnil,omitempty" name:"IngressClassName"`

	// <p>付费类型。参考值：<br>0：后付费（默认值）<br>1：预付费（接口暂不支持创建预付费实例）</p>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>公网相关配置</p>
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`

	// <p>关联的prometheus ID</p>
	PromId *string `json:"PromId,omitnil,omitempty" name:"PromId"`

	// <p>是否开启HTTP 80 端口的访问</p>
	EnableHttpPort *bool `json:"EnableHttpPort,omitnil,omitempty" name:"EnableHttpPort"`
}

type CreateCloudNativeAPIGatewayRequest struct {
	*tchttp.BaseRequest
	
	// <p>云原生API网关名字, 最多支持60个字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>云原生API网关类型, 目前只支持kong。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>云原生API网关版本。参考值：</p><ul><li>2.4.1</li><li>2.5.1</li></ul>
	GatewayVersion *string `json:"GatewayVersion,omitnil,omitempty" name:"GatewayVersion"`

	// <p>云原生API网关节点配置。</p>
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// <p>云原生API网关vpc配置。</p>
	VpcConfig *CloudNativeAPIGatewayVpcConfig `json:"VpcConfig,omitnil,omitempty" name:"VpcConfig"`

	// <p>云原生API网关描述信息, 最多支持120个字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>标签列表</p>
	Tags []*InstanceTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否开启 CLS 日志。默认值：fasle</p>
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// <p>产品版本</p><p>枚举值：</p><ul><li>STANDARD： 标准版</li><li>PROFESSIONAL： 专业版</li></ul>
	FeatureVersion *string `json:"FeatureVersion,omitnil,omitempty" name:"FeatureVersion"`

	// <p>公网出流量带宽，[1,2048]Mbps</p>
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>实例实际的地域信息，默认值：ap-guangzhou</p>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>ingress Class名称</p>
	IngressClassName *string `json:"IngressClassName,omitnil,omitempty" name:"IngressClassName"`

	// <p>付费类型。参考值：<br>0：后付费（默认值）<br>1：预付费（接口暂不支持创建预付费实例）</p>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>公网相关配置</p>
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`

	// <p>关联的prometheus ID</p>
	PromId *string `json:"PromId,omitnil,omitempty" name:"PromId"`

	// <p>是否开启HTTP 80 端口的访问</p>
	EnableHttpPort *bool `json:"EnableHttpPort,omitnil,omitempty" name:"EnableHttpPort"`
}

func (r *CreateCloudNativeAPIGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Type")
	delete(f, "GatewayVersion")
	delete(f, "NodeConfig")
	delete(f, "VpcConfig")
	delete(f, "Description")
	delete(f, "Tags")
	delete(f, "EnableCls")
	delete(f, "FeatureVersion")
	delete(f, "InternetMaxBandwidthOut")
	delete(f, "EngineRegion")
	delete(f, "IngressClassName")
	delete(f, "TradeType")
	delete(f, "InternetConfig")
	delete(f, "PromId")
	delete(f, "EnableHttpPort")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayResponseParams struct {
	// <p>创建云原生API网关实例响应结果。</p>
	Result *CreateCloudNativeAPIGatewayResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateCloudNativeAPIGatewayResult struct {
	// 云原生API网关ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 云原生网关状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayRouteRateLimitRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

type CreateCloudNativeAPIGatewayRouteRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

func (r *CreateCloudNativeAPIGatewayRouteRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayRouteRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "LimitDetail")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayRouteRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayRouteRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayRouteRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayRouteRateLimitResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayRouteRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayRouteRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayRouteRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>所属服务的ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>路由的名字，实例级别唯一，可以不提供</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>路由的方法，其中方法可选值：</p><ul><li>GET</li><li>POST</li><li>DELETE</li><li>PUT</li><li>OPTIONS</li><li>PATCH</li><li>HEAD</li><li>ANY</li><li>TRACE</li><li>COPY</li><li>MOVE</li><li>PROPFIND</li><li>PROPPATCH</li><li>MKCOL</li><li>LOCK</li><li>UNLOCK</li></ul>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由的域名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>路由的路径</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>路由的协议，可选</p><ul><li>https</li><li>http</li></ul>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>转发到后端时是否保留Host</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>https重定向状态码</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>转发到后端时是否StripPath</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>是否开启强制HTTPS</p>
	//
	// Deprecated: ForceHttps is deprecated.
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>四层匹配的目的端口</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>路由的Headers</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>是否缓存请求body，默认true</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>是否缓存响应body，默认true</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>正则优先级</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>queryString参数</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>路由级超时时间，单位ms</p>
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

type CreateCloudNativeAPIGatewayRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>所属服务的ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>路由的名字，实例级别唯一，可以不提供</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>路由的方法，其中方法可选值：</p><ul><li>GET</li><li>POST</li><li>DELETE</li><li>PUT</li><li>OPTIONS</li><li>PATCH</li><li>HEAD</li><li>ANY</li><li>TRACE</li><li>COPY</li><li>MOVE</li><li>PROPFIND</li><li>PROPPATCH</li><li>MKCOL</li><li>LOCK</li><li>UNLOCK</li></ul>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由的域名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>路由的路径</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>路由的协议，可选</p><ul><li>https</li><li>http</li></ul>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>转发到后端时是否保留Host</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>https重定向状态码</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>转发到后端时是否StripPath</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>是否开启强制HTTPS</p>
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>四层匹配的目的端口</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>路由的Headers</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>是否缓存请求body，默认true</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>是否缓存响应body，默认true</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>正则优先级</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>queryString参数</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>路由级超时时间，单位ms</p>
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

func (r *CreateCloudNativeAPIGatewayRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceID")
	delete(f, "RouteName")
	delete(f, "Methods")
	delete(f, "Hosts")
	delete(f, "Paths")
	delete(f, "Protocols")
	delete(f, "PreserveHost")
	delete(f, "HttpsRedirectStatusCode")
	delete(f, "StripPath")
	delete(f, "ForceHttps")
	delete(f, "DestinationPorts")
	delete(f, "Headers")
	delete(f, "RequestBuffering")
	delete(f, "ResponseBuffering")
	delete(f, "RegexPriority")
	delete(f, "QueryStringParameters")
	delete(f, "Timeout")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayRouteResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayRouteResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayRouteResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥生成方式。</p><p>枚举值：</p><ul><li>System：系统自动生成</li><li>Custom：用户自定义（需传 SecretValue）</li><li>KMS：使用 KMS 密钥（需传 KmsKeyName 与 KmsKeyVersion）</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>密钥名称，2-60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>密钥归属资源类型。</p><p>枚举值：</p><ul><li>Consumer：消费者</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>密钥协议类型。</p><p>枚举值：</p><ul><li>ApiKey</li><li>Basic</li><li>Hmac</li><li>OAuth2</li><li>JWT</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>密钥描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>JWT凭证配置</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS 密钥名称。GenerateType=KMS 时必填。</p>
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS 密钥版本。GenerateType=KMS 时必填。</p>
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>OAuth2.0凭证配置</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC凭证配置</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>第三方平台类型</p><p>枚举值：</p><ul><li>Dify： Dify平台</li></ul>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>密钥值，长度 8-256。GenerateType=Custom 时必填。</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>AK/SK凭证配置</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM凭证配置</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token凭证配置</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>自定义Header凭证配置</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>自定义Query参数凭证配置</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>Basic Auth凭证配置</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>消费者私有 API Key 有效期配置，仅网关版本 &gt;= 3.9.9 支持。省略时默认 90 天、Asia/Shanghai（可受服务端策略限制）；旧版本省略仍为永久，显式传入则拒绝。不可为 null；不接受客户端过期时间戳。 仅 ResourceType=Consumer 且 SecretType=ApiKey 可配置；KMS 有限期受服务端同步能力限制。</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

type CreateCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥生成方式。</p><p>枚举值：</p><ul><li>System：系统自动生成</li><li>Custom：用户自定义（需传 SecretValue）</li><li>KMS：使用 KMS 密钥（需传 KmsKeyName 与 KmsKeyVersion）</li></ul>
	GenerateType *string `json:"GenerateType,omitnil,omitempty" name:"GenerateType"`

	// <p>密钥名称，2-60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>密钥归属资源类型。</p><p>枚举值：</p><ul><li>Consumer：消费者</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>密钥协议类型。</p><p>枚举值：</p><ul><li>ApiKey</li><li>Basic</li><li>Hmac</li><li>OAuth2</li><li>JWT</li></ul>
	SecretType *string `json:"SecretType,omitnil,omitempty" name:"SecretType"`

	// <p>密钥描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>JWT凭证配置</p>
	JWTCredentialConfig *AIGWJWTCredentialConfig `json:"JWTCredentialConfig,omitnil,omitempty" name:"JWTCredentialConfig"`

	// <p>KMS 密钥名称。GenerateType=KMS 时必填。</p>
	KmsKeyName *string `json:"KmsKeyName,omitnil,omitempty" name:"KmsKeyName"`

	// <p>KMS 密钥版本。GenerateType=KMS 时必填。</p>
	KmsKeyVersion *string `json:"KmsKeyVersion,omitnil,omitempty" name:"KmsKeyVersion"`

	// <p>OAuth2.0凭证配置</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC凭证配置</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>第三方平台类型</p><p>枚举值：</p><ul><li>Dify： Dify平台</li></ul>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>密钥值，长度 8-256。GenerateType=Custom 时必填。</p>
	SecretValue *string `json:"SecretValue,omitnil,omitempty" name:"SecretValue"`

	// <p>AK/SK凭证配置</p>
	AKSKCredentialConfig *AIGWAKSKCredentialConfig `json:"AKSKCredentialConfig,omitnil,omitempty" name:"AKSKCredentialConfig"`

	// <p>CAM凭证配置</p>
	CAMCredentialConfig *AIGWCAMCredentialConfig `json:"CAMCredentialConfig,omitnil,omitempty" name:"CAMCredentialConfig"`

	// <p>Bearer Token凭证配置</p>
	BearerTokenCredentialConfig *AIGWBearerTokenCredentialConfig `json:"BearerTokenCredentialConfig,omitnil,omitempty" name:"BearerTokenCredentialConfig"`

	// <p>自定义Header凭证配置</p>
	CustomHeaderCredentialConfig *AIGWCustomHeaderCredentialConfig `json:"CustomHeaderCredentialConfig,omitnil,omitempty" name:"CustomHeaderCredentialConfig"`

	// <p>自定义Query参数凭证配置</p>
	QueryParamCredentialConfig *AIGWQueryParamCredentialConfig `json:"QueryParamCredentialConfig,omitnil,omitempty" name:"QueryParamCredentialConfig"`

	// <p>Basic Auth凭证配置</p>
	BasicCredentialConfig *AIGWBasicCredentialConfig `json:"BasicCredentialConfig,omitnil,omitempty" name:"BasicCredentialConfig"`

	// <p>消费者私有 API Key 有效期配置，仅网关版本 &gt;= 3.9.9 支持。省略时默认 90 天、Asia/Shanghai（可受服务端策略限制）；旧版本省略仍为永久，显式传入则拒绝。不可为 null；不接受客户端过期时间戳。 仅 ResourceType=Consumer 且 SecretType=ApiKey 可配置；KMS 有限期受服务端同步能力限制。</p>
	Validity *APIKeyValidity `json:"Validity,omitnil,omitempty" name:"Validity"`
}

func (r *CreateCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GenerateType")
	delete(f, "Name")
	delete(f, "ResourceType")
	delete(f, "SecretType")
	delete(f, "Description")
	delete(f, "JWTCredentialConfig")
	delete(f, "KmsKeyName")
	delete(f, "KmsKeyVersion")
	delete(f, "OAuthCredentialConfig")
	delete(f, "OIDCCredentialConfig")
	delete(f, "Provider")
	delete(f, "SecretValue")
	delete(f, "AKSKCredentialConfig")
	delete(f, "CAMCredentialConfig")
	delete(f, "BearerTokenCredentialConfig")
	delete(f, "CustomHeaderCredentialConfig")
	delete(f, "QueryParamCredentialConfig")
	delete(f, "BasicCredentialConfig")
	delete(f, "Validity")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// <p>创建结果。包含成功标识与新建资源 ID。</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateCloudNativeAPIGatewayServerGroupResult struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayServiceRateLimitRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

type CreateCloudNativeAPIGatewayServiceRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

func (r *CreateCloudNativeAPIGatewayServiceRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayServiceRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "LimitDetail")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayServiceRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayServiceRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayServiceRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayServiceRateLimitResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayServiceRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayServiceRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayServiceRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 请求协议：
	// - https
	// - http
	// - tcp
	// - udp
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 超时时间，单位ms
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 重试次数
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 服务类型: 
	// - Kubernetes 
	// - Registry
	// - IPList
	// - HostIP
	// - Scf	
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 服务配置信息
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type CreateCloudNativeAPIGatewayServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 请求协议：
	// - https
	// - http
	// - tcp
	// - udp
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 超时时间，单位ms
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 重试次数
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 服务类型: 
	// - Kubernetes 
	// - Registry
	// - IPList
	// - HostIP
	// - Scf	
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 服务配置信息
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

func (r *CreateCloudNativeAPIGatewayServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Protocol")
	delete(f, "Timeout")
	delete(f, "Retries")
	delete(f, "UpstreamType")
	delete(f, "UpstreamInfo")
	delete(f, "Path")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayServiceResponseParams struct {
	// 网关服务创建结果
	Result *CreateGatewayServiceResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayServiceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigFileGroupRequestParams struct {
	// tse 实例 id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件组实体
	ConfigFileGroup *ConfigFileGroup `json:"ConfigFileGroup,omitnil,omitempty" name:"ConfigFileGroup"`
}

type CreateConfigFileGroupRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例 id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件组实体
	ConfigFileGroup *ConfigFileGroup `json:"ConfigFileGroup,omitnil,omitempty" name:"ConfigFileGroup"`
}

func (r *CreateConfigFileGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigFileGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFileGroup")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConfigFileGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigFileGroupResponseParams struct {
	// 是否创建成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConfigFileGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateConfigFileGroupResponseParams `json:"Response"`
}

func (r *CreateConfigFileGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigFileGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigFileRequestParams struct {
	// TSE 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表详情
	ConfigFile *ConfigFile `json:"ConfigFile,omitnil,omitempty" name:"ConfigFile"`
}

type CreateConfigFileRequest struct {
	*tchttp.BaseRequest
	
	// TSE 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表详情
	ConfigFile *ConfigFile `json:"ConfigFile,omitnil,omitempty" name:"ConfigFile"`
}

func (r *CreateConfigFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFile")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateConfigFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateConfigFileResponseParams struct {
	// 是否创建成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 创建的配置文件Id
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateConfigFileResponse struct {
	*tchttp.BaseResponse
	Response *CreateConfigFileResponseParams `json:"Response"`
}

func (r *CreateConfigFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateConfigFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEngineRequestParams struct {
	// <p>引擎类型。参考值：</p><ul><li>zookeeper</li><li>nacos</li><li>consul</li><li>apollo</li><li>eureka</li><li>polaris</li></ul>
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// <p>引擎的开源版本。每种引擎支持的开源版本不同，请参考产品文档或者控制台购买页</p>
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// <p>引擎的产品版本。参考值：</p><ul><li>STANDARD： 标准版</li><li>PROFESSIONAL: 专业版（Zookeeper）/企业版（PolarisMesh）</li></ul><p>引擎各版本及可选择的规格、节点数说明：<br>apollo - STANDARD版本<br>规格列表：1C2G、2C4G、4C8G、8C16G、16C32G<br>节点数：1，2，3，4，5</p><p>eureka - STANDARD版本<br>规格列表：1C2G、2C4G、4C8G、8C16G、16C32G<br>节点数：3，4，5</p><p>polarismesh - STANDARD版本<br>规格列表：NUM50、NUM100、NUM200、NUM500、NUM1000、NUM5000、NUM10000、NUM50000</p><p>兼容原spec-xxxxxx形式的规格ID</p>
	EngineProductVersion *string `json:"EngineProductVersion,omitnil,omitempty" name:"EngineProductVersion"`

	// <p>引擎所在地域。参考值说明：<br>中国区 参考值：</p><ul><li>ap-guangzhou：广州</li><li>ap-beijing：北京</li><li>ap-chengdu：成都</li><li>ap-chongqing：重庆</li><li>ap-nanjing：南京</li><li>ap-shanghai：上海</li><li>ap-hongkong：香港</li><li>ap-taipei：台北<br>亚太区 参考值：</li><li>ap-jakarta：雅加达</li><li>ap-singapore：新加坡<br>北美区 参考值</li><li>na-siliconvalley：硅谷</li><li>na-ashburn: 弗吉尼亚<br>金融专区 参考值</li><li>ap-beijing-fsi：北京金融</li><li>ap-shanghai-fsi：上海金融</li><li>ap-shenzhen-fsi：深圳金融</li></ul>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>引擎名称。参考值：</p><ul><li>eurek-test</li></ul>
	EngineName *string `json:"EngineName,omitnil,omitempty" name:"EngineName"`

	// <p>付费类型。参考值：</p><ul><li>0：后付费</li><li>1：预付费（接口暂不支持创建预付费实例）</li></ul>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>引擎的节点规格 ID。参见EngineProductVersion字段说明<br>北极星支持的引擎规格ID与节点数对应关系：<br>基础版：<br>spec-c160bas1 500<br>spec-c160bas2 1000<br>spec-c160bas3 2000<br>spec-c160bas4 5000<br>spec-c160bas5 10000<br>spec-c160bas6 20000<br>spec-c160bas7 50000<br>企业版：<br>spec-c160pro50 50<br>spec-c160pro100 100<br>spec-c160pro200 200<br>spec-c160pro500 500<br>spec-c160pro1k 1000<br>spec-c160pro5k 5000<br>spec-c160pro10k 10000<br>spec-c160pro20k 20000<br>spec-c160pro50k 50000<br>开发版：<br>spec-c160dev1 50</p>
	EngineResourceSpec *string `json:"EngineResourceSpec,omitnil,omitempty" name:"EngineResourceSpec"`

	// <p>引擎的节点数量。参见EngineProductVersion字段说明</p>
	EngineNodeNum *int64 `json:"EngineNodeNum,omitnil,omitempty" name:"EngineNodeNum"`

	// <p>VPC ID。在 VPC 的子网内分配一个 IP 作为引擎的访问地址。参考值：</p><ul><li>vpc-conz6aix</li></ul>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网 ID。在 VPC 的子网内分配一个 IP 作为引擎的访问地址。参考值：</p><ul><li>subnet-ahde9me9</li></ul>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Apollo 环境配置参数列表。参数说明：<br>如果创建Apollo类型，此参数为必填的环境信息列表，最多可选4个环境。环境信息参数说明：</p><ul><li>Name：环境名。参考值：prod, dev, fat, uat</li><li>EngineResourceSpec：环境内引擎的节点规格ID。参见EngineProductVersion参数说明</li><li>EngineNodeNum：环境内引擎的节点数量。参见EngineProductVersion参数说明，其中prod环境支持的节点数为2，3，4，5</li><li>StorageCapacity：配置存储空间大小，以GB为单位，步长为5.参考值：35</li><li>VpcId：VPC ID。参考值：vpc-conz6aix</li><li>SubnetId：子网 ID。参考值：subnet-ahde9me9</li></ul>
	ApolloEnvParams []*ApolloEnvParam `json:"ApolloEnvParams,omitnil,omitempty" name:"ApolloEnvParams"`

	// <p>引擎的标签列表。用户自定义的key/value形式，无参考值</p>
	EngineTags []*InstanceTagInfo `json:"EngineTags,omitnil,omitempty" name:"EngineTags"`

	// <p>引擎的初始账号信息。可设置参数：</p><ul><li>Name：控制台初始用户名</li><li>Password：控制台初始密码</li><li>Token：引擎接口的管理员 Token</li></ul>
	EngineAdmin *EngineAdmin `json:"EngineAdmin,omitnil,omitempty" name:"EngineAdmin"`

	// <p>预付费时长，以月为单位</p>
	PrepaidPeriod *int64 `json:"PrepaidPeriod,omitnil,omitempty" name:"PrepaidPeriod"`

	// <p>自动续费标记，仅预付费使用。参考值：</p><ul><li>0：不自动续费</li><li>1：自动续费</li></ul>
	PrepaidRenewFlag *int64 `json:"PrepaidRenewFlag,omitnil,omitempty" name:"PrepaidRenewFlag"`

	// <p>跨地域部署的引擎地域配置详情<br>zk标准版没有跨地域部署，请不要填写<br>zk专业版跨地域部署开启了固定Leader所在地域，需要满足以下条件</p><ul><li>固定Leader所在地域当前仅支持跨两个地域</li><li>leader地域的副本数必须是3/2 + 1，5/2+1，7/2+1，也就是 2，3，4</li></ul>
	EngineRegionInfos []*EngineRegionInfo `json:"EngineRegionInfos,omitnil,omitempty" name:"EngineRegionInfos"`

	// <p>zk标准版请填CLOUD_PREMIUM，zk标准版无法选择磁盘类型和磁盘容量，默认为CLOUD_PREMIUM<br>zk专业版可以为：CLOUD_SSD,CLOUD_SSD_PLUS,CLOUD_PREMIUM</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>zk标准版请填50，zk标准版无法选择磁盘类型和磁盘容量，磁盘容量默认为50</p>
	StorageCapacity *int64 `json:"StorageCapacity,omitnil,omitempty" name:"StorageCapacity"`

	// <p>zk专业版至多有两个盘，且磁盘的容量在50-3200之间<br>如果只有一个磁盘，storageCapacity与storageOption里面的capacity应该一致</p>
	StorageOption []*StorageOption `json:"StorageOption,omitnil,omitempty" name:"StorageOption"`

	// <p>ZK引擎实例，可用区分布约束，STRICT:强约束，PERMISSIVE: 弱约束</p>
	AffinityConstraint *string `json:"AffinityConstraint,omitnil,omitempty" name:"AffinityConstraint"`

	// <p>指定zone id列表</p>
	ZoneIds []*int64 `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>地域特殊标签，用于区分相同地域，不通的业务属性</p>
	EngineRegionTag *string `json:"EngineRegionTag,omitnil,omitempty" name:"EngineRegionTag"`

	// <p>Zookeeper 环境配置参数列表</p>
	ZooKeeperConfigInfoList []*ZooKeeperConfigInfo `json:"ZooKeeperConfigInfoList,omitnil,omitempty" name:"ZooKeeperConfigInfoList"`
}

type CreateEngineRequest struct {
	*tchttp.BaseRequest
	
	// <p>引擎类型。参考值：</p><ul><li>zookeeper</li><li>nacos</li><li>consul</li><li>apollo</li><li>eureka</li><li>polaris</li></ul>
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// <p>引擎的开源版本。每种引擎支持的开源版本不同，请参考产品文档或者控制台购买页</p>
	EngineVersion *string `json:"EngineVersion,omitnil,omitempty" name:"EngineVersion"`

	// <p>引擎的产品版本。参考值：</p><ul><li>STANDARD： 标准版</li><li>PROFESSIONAL: 专业版（Zookeeper）/企业版（PolarisMesh）</li></ul><p>引擎各版本及可选择的规格、节点数说明：<br>apollo - STANDARD版本<br>规格列表：1C2G、2C4G、4C8G、8C16G、16C32G<br>节点数：1，2，3，4，5</p><p>eureka - STANDARD版本<br>规格列表：1C2G、2C4G、4C8G、8C16G、16C32G<br>节点数：3，4，5</p><p>polarismesh - STANDARD版本<br>规格列表：NUM50、NUM100、NUM200、NUM500、NUM1000、NUM5000、NUM10000、NUM50000</p><p>兼容原spec-xxxxxx形式的规格ID</p>
	EngineProductVersion *string `json:"EngineProductVersion,omitnil,omitempty" name:"EngineProductVersion"`

	// <p>引擎所在地域。参考值说明：<br>中国区 参考值：</p><ul><li>ap-guangzhou：广州</li><li>ap-beijing：北京</li><li>ap-chengdu：成都</li><li>ap-chongqing：重庆</li><li>ap-nanjing：南京</li><li>ap-shanghai：上海</li><li>ap-hongkong：香港</li><li>ap-taipei：台北<br>亚太区 参考值：</li><li>ap-jakarta：雅加达</li><li>ap-singapore：新加坡<br>北美区 参考值</li><li>na-siliconvalley：硅谷</li><li>na-ashburn: 弗吉尼亚<br>金融专区 参考值</li><li>ap-beijing-fsi：北京金融</li><li>ap-shanghai-fsi：上海金融</li><li>ap-shenzhen-fsi：深圳金融</li></ul>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>引擎名称。参考值：</p><ul><li>eurek-test</li></ul>
	EngineName *string `json:"EngineName,omitnil,omitempty" name:"EngineName"`

	// <p>付费类型。参考值：</p><ul><li>0：后付费</li><li>1：预付费（接口暂不支持创建预付费实例）</li></ul>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>引擎的节点规格 ID。参见EngineProductVersion字段说明<br>北极星支持的引擎规格ID与节点数对应关系：<br>基础版：<br>spec-c160bas1 500<br>spec-c160bas2 1000<br>spec-c160bas3 2000<br>spec-c160bas4 5000<br>spec-c160bas5 10000<br>spec-c160bas6 20000<br>spec-c160bas7 50000<br>企业版：<br>spec-c160pro50 50<br>spec-c160pro100 100<br>spec-c160pro200 200<br>spec-c160pro500 500<br>spec-c160pro1k 1000<br>spec-c160pro5k 5000<br>spec-c160pro10k 10000<br>spec-c160pro20k 20000<br>spec-c160pro50k 50000<br>开发版：<br>spec-c160dev1 50</p>
	EngineResourceSpec *string `json:"EngineResourceSpec,omitnil,omitempty" name:"EngineResourceSpec"`

	// <p>引擎的节点数量。参见EngineProductVersion字段说明</p>
	EngineNodeNum *int64 `json:"EngineNodeNum,omitnil,omitempty" name:"EngineNodeNum"`

	// <p>VPC ID。在 VPC 的子网内分配一个 IP 作为引擎的访问地址。参考值：</p><ul><li>vpc-conz6aix</li></ul>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网 ID。在 VPC 的子网内分配一个 IP 作为引擎的访问地址。参考值：</p><ul><li>subnet-ahde9me9</li></ul>
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// <p>Apollo 环境配置参数列表。参数说明：<br>如果创建Apollo类型，此参数为必填的环境信息列表，最多可选4个环境。环境信息参数说明：</p><ul><li>Name：环境名。参考值：prod, dev, fat, uat</li><li>EngineResourceSpec：环境内引擎的节点规格ID。参见EngineProductVersion参数说明</li><li>EngineNodeNum：环境内引擎的节点数量。参见EngineProductVersion参数说明，其中prod环境支持的节点数为2，3，4，5</li><li>StorageCapacity：配置存储空间大小，以GB为单位，步长为5.参考值：35</li><li>VpcId：VPC ID。参考值：vpc-conz6aix</li><li>SubnetId：子网 ID。参考值：subnet-ahde9me9</li></ul>
	ApolloEnvParams []*ApolloEnvParam `json:"ApolloEnvParams,omitnil,omitempty" name:"ApolloEnvParams"`

	// <p>引擎的标签列表。用户自定义的key/value形式，无参考值</p>
	EngineTags []*InstanceTagInfo `json:"EngineTags,omitnil,omitempty" name:"EngineTags"`

	// <p>引擎的初始账号信息。可设置参数：</p><ul><li>Name：控制台初始用户名</li><li>Password：控制台初始密码</li><li>Token：引擎接口的管理员 Token</li></ul>
	EngineAdmin *EngineAdmin `json:"EngineAdmin,omitnil,omitempty" name:"EngineAdmin"`

	// <p>预付费时长，以月为单位</p>
	PrepaidPeriod *int64 `json:"PrepaidPeriod,omitnil,omitempty" name:"PrepaidPeriod"`

	// <p>自动续费标记，仅预付费使用。参考值：</p><ul><li>0：不自动续费</li><li>1：自动续费</li></ul>
	PrepaidRenewFlag *int64 `json:"PrepaidRenewFlag,omitnil,omitempty" name:"PrepaidRenewFlag"`

	// <p>跨地域部署的引擎地域配置详情<br>zk标准版没有跨地域部署，请不要填写<br>zk专业版跨地域部署开启了固定Leader所在地域，需要满足以下条件</p><ul><li>固定Leader所在地域当前仅支持跨两个地域</li><li>leader地域的副本数必须是3/2 + 1，5/2+1，7/2+1，也就是 2，3，4</li></ul>
	EngineRegionInfos []*EngineRegionInfo `json:"EngineRegionInfos,omitnil,omitempty" name:"EngineRegionInfos"`

	// <p>zk标准版请填CLOUD_PREMIUM，zk标准版无法选择磁盘类型和磁盘容量，默认为CLOUD_PREMIUM<br>zk专业版可以为：CLOUD_SSD,CLOUD_SSD_PLUS,CLOUD_PREMIUM</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>zk标准版请填50，zk标准版无法选择磁盘类型和磁盘容量，磁盘容量默认为50</p>
	StorageCapacity *int64 `json:"StorageCapacity,omitnil,omitempty" name:"StorageCapacity"`

	// <p>zk专业版至多有两个盘，且磁盘的容量在50-3200之间<br>如果只有一个磁盘，storageCapacity与storageOption里面的capacity应该一致</p>
	StorageOption []*StorageOption `json:"StorageOption,omitnil,omitempty" name:"StorageOption"`

	// <p>ZK引擎实例，可用区分布约束，STRICT:强约束，PERMISSIVE: 弱约束</p>
	AffinityConstraint *string `json:"AffinityConstraint,omitnil,omitempty" name:"AffinityConstraint"`

	// <p>指定zone id列表</p>
	ZoneIds []*int64 `json:"ZoneIds,omitnil,omitempty" name:"ZoneIds"`

	// <p>地域特殊标签，用于区分相同地域，不通的业务属性</p>
	EngineRegionTag *string `json:"EngineRegionTag,omitnil,omitempty" name:"EngineRegionTag"`

	// <p>Zookeeper 环境配置参数列表</p>
	ZooKeeperConfigInfoList []*ZooKeeperConfigInfo `json:"ZooKeeperConfigInfoList,omitnil,omitempty" name:"ZooKeeperConfigInfoList"`
}

func (r *CreateEngineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEngineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "EngineType")
	delete(f, "EngineVersion")
	delete(f, "EngineProductVersion")
	delete(f, "EngineRegion")
	delete(f, "EngineName")
	delete(f, "TradeType")
	delete(f, "EngineResourceSpec")
	delete(f, "EngineNodeNum")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "ApolloEnvParams")
	delete(f, "EngineTags")
	delete(f, "EngineAdmin")
	delete(f, "PrepaidPeriod")
	delete(f, "PrepaidRenewFlag")
	delete(f, "EngineRegionInfos")
	delete(f, "StorageType")
	delete(f, "StorageCapacity")
	delete(f, "StorageOption")
	delete(f, "AffinityConstraint")
	delete(f, "ZoneIds")
	delete(f, "EngineRegionTag")
	delete(f, "ZooKeeperConfigInfoList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateEngineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateEngineResponseParams struct {
	// <p>引擎实例 ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateEngineResponse struct {
	*tchttp.BaseResponse
	Response *CreateEngineResponseParams `json:"Response"`
}

func (r *CreateEngineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateEngineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreateGatewayServiceResult struct {
	// 网关服务ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

// Predefined struct for user
type CreateGovernanceAliasRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名所指向的服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type CreateGovernanceAliasRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名所指向的服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

func (r *CreateGovernanceAliasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceAliasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Alias")
	delete(f, "AliasNamespace")
	delete(f, "Service")
	delete(f, "Namespace")
	delete(f, "Comment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGovernanceAliasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceAliasResponseParams struct {
	// 创建是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGovernanceAliasResponse struct {
	*tchttp.BaseResponse
	Response *CreateGovernanceAliasResponseParams `json:"Response"`
}

func (r *CreateGovernanceAliasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceAliasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceInstancesRequestParams struct {
	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务实例信息。</p>
	GovernanceInstances []*GovernanceInstanceInput `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

type CreateGovernanceInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务实例信息。</p>
	GovernanceInstances []*GovernanceInstanceInput `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

func (r *CreateGovernanceInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceInstances")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGovernanceInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceInstancesResponseParams struct {
	// <p>创建是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGovernanceInstancesResponse struct {
	*tchttp.BaseResponse
	Response *CreateGovernanceInstancesResponseParams `json:"Response"`
}

func (r *CreateGovernanceInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceLaneGroupsRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*GovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

type CreateGovernanceLaneGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*GovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

func (r *CreateGovernanceLaneGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceLaneGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LaneGroups")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGovernanceLaneGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceLaneGroupsResponseParams struct {
	// 是否创建成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGovernanceLaneGroupsResponse struct {
	*tchttp.BaseResponse
	Response *CreateGovernanceLaneGroupsResponseParams `json:"Response"`
}

func (r *CreateGovernanceLaneGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceLaneGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceNamespacesRequestParams struct {
	// tse 实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

type CreateGovernanceNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

func (r *CreateGovernanceNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceNamespaces")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGovernanceNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceNamespacesResponseParams struct {
	// 操作是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGovernanceNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *CreateGovernanceNamespacesResponseParams `json:"Response"`
}

func (r *CreateGovernanceNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceServicesRequestParams struct {
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

type CreateGovernanceServicesRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

func (r *CreateGovernanceServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceServices")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateGovernanceServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateGovernanceServicesResponseParams struct {
	// 创建是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateGovernanceServicesResponse struct {
	*tchttp.BaseResponse
	Response *CreateGovernanceServicesResponseParams `json:"Response"`
}

func (r *CreateGovernanceServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateGovernanceServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNativeGatewayServerGroupRequestParams struct {
	// 网关实例id。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 节点配置
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// 子网id
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 公网带宽信息
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 公网配置。
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`
}

type CreateNativeGatewayServerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 节点配置
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// 子网id
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 公网带宽信息
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 公网配置。
	InternetConfig *InternetConfig `json:"InternetConfig,omitnil,omitempty" name:"InternetConfig"`
}

func (r *CreateNativeGatewayServerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNativeGatewayServerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "NodeConfig")
	delete(f, "SubnetId")
	delete(f, "Description")
	delete(f, "InternetMaxBandwidthOut")
	delete(f, "InternetConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNativeGatewayServerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNativeGatewayServerGroupResponseParams struct {
	// 网关分组创建信息
	Result *CreateCloudNativeAPIGatewayServerGroupResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNativeGatewayServerGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateNativeGatewayServerGroupResponseParams `json:"Response"`
}

func (r *CreateNativeGatewayServerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNativeGatewayServerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNativeGatewayServiceSourceRequestParams struct {
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源类型，参考值：
	// - TSE-Nacos 
	// - TSE-Consul 
	// - TSE-PolarisMesh
	// - Customer-Nacos
	// - Customer-Consul
	// - Customer-PolarisMesh
	// - TSF
	// - TKE
	// - EKS
	// - PrivateDNS
	// - Customer-DNS
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 服务来源实例ID，当SourceType的值不为PrivateDNS或Customer-DNS时，必填
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源实例名称，当SourceType的值不为PrivateDNS时，必填
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 服务来源实例额外信息
	SourceInfo *SourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

type CreateNativeGatewayServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源类型，参考值：
	// - TSE-Nacos 
	// - TSE-Consul 
	// - TSE-PolarisMesh
	// - Customer-Nacos
	// - Customer-Consul
	// - Customer-PolarisMesh
	// - TSF
	// - TKE
	// - EKS
	// - PrivateDNS
	// - Customer-DNS
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 服务来源实例ID，当SourceType的值不为PrivateDNS或Customer-DNS时，必填
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源实例名称，当SourceType的值不为PrivateDNS时，必填
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 服务来源实例额外信息
	SourceInfo *SourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

func (r *CreateNativeGatewayServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNativeGatewayServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayID")
	delete(f, "SourceType")
	delete(f, "SourceID")
	delete(f, "SourceName")
	delete(f, "SourceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateNativeGatewayServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateNativeGatewayServiceSourceResponseParams struct {
	// 创建是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 服务来源ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateNativeGatewayServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateNativeGatewayServiceSourceResponseParams `json:"Response"`
}

func (r *CreateNativeGatewayServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateNativeGatewayServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayCORSRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 跨域 Access-Control-Allow-Origin
	Origins []*string `json:"Origins,omitnil,omitempty" name:"Origins"`

	// 跨域 Access-Control-Allow-Headers header
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`

	// 跨域 Access-Control-Allow-Methods
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// 跨域 Access-Control-Expose-Headers
	ExposedHeaders []*string `json:"ExposedHeaders,omitnil,omitempty" name:"ExposedHeaders"`

	// preflight 请求缓存时间
	MaxAge *int64 `json:"MaxAge,omitnil,omitempty" name:"MaxAge"`

	// 跨域 Access-Control-Allow-Credentials
	Credentials *bool `json:"Credentials,omitnil,omitempty" name:"Credentials"`

	// 是否把OPTIONS请求透传后端
	PreFlightContinue *bool `json:"PreFlightContinue,omitnil,omitempty" name:"PreFlightContinue"`
}

type CreateOrModifyCloudNativeAPIGatewayCORSRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 跨域 Access-Control-Allow-Origin
	Origins []*string `json:"Origins,omitnil,omitempty" name:"Origins"`

	// 跨域 Access-Control-Allow-Headers header
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`

	// 跨域 Access-Control-Allow-Methods
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// 跨域 Access-Control-Expose-Headers
	ExposedHeaders []*string `json:"ExposedHeaders,omitnil,omitempty" name:"ExposedHeaders"`

	// preflight 请求缓存时间
	MaxAge *int64 `json:"MaxAge,omitnil,omitempty" name:"MaxAge"`

	// 跨域 Access-Control-Allow-Credentials
	Credentials *bool `json:"Credentials,omitnil,omitempty" name:"Credentials"`

	// 是否把OPTIONS请求透传后端
	PreFlightContinue *bool `json:"PreFlightContinue,omitnil,omitempty" name:"PreFlightContinue"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayCORSRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayCORSRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	delete(f, "Enabled")
	delete(f, "Origins")
	delete(f, "Headers")
	delete(f, "Methods")
	delete(f, "ExposedHeaders")
	delete(f, "MaxAge")
	delete(f, "Credentials")
	delete(f, "PreFlightContinue")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOrModifyCloudNativeAPIGatewayCORSRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayCORSResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOrModifyCloudNativeAPIGatewayCORSResponse struct {
	*tchttp.BaseResponse
	Response *CreateOrModifyCloudNativeAPIGatewayCORSResponseParams `json:"Response"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayCORSResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayCORSResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 访问控制类型：whiteList｜blackList
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 访问控制类型：whiteList｜blackList
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	delete(f, "Enabled")
	delete(f, "RestrictionType")
	delete(f, "AddressList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrModifyCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrUpdateConfigFileAndReleaseRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表详情	
	ConfigFilePublishInfo *ConfigFilePublishInfo `json:"ConfigFilePublishInfo,omitnil,omitempty" name:"ConfigFilePublishInfo"`

	// 控制开启校验配置版本是否已经存在
	StrictEnable *bool `json:"StrictEnable,omitnil,omitempty" name:"StrictEnable"`
}

type CreateOrUpdateConfigFileAndReleaseRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表详情	
	ConfigFilePublishInfo *ConfigFilePublishInfo `json:"ConfigFilePublishInfo,omitnil,omitempty" name:"ConfigFilePublishInfo"`

	// 控制开启校验配置版本是否已经存在
	StrictEnable *bool `json:"StrictEnable,omitnil,omitempty" name:"StrictEnable"`
}

func (r *CreateOrUpdateConfigFileAndReleaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrUpdateConfigFileAndReleaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFilePublishInfo")
	delete(f, "StrictEnable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateOrUpdateConfigFileAndReleaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateOrUpdateConfigFileAndReleaseResponseParams struct {
	// 操作是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 配置发布Id
	ConfigFileReleaseId *string `json:"ConfigFileReleaseId,omitnil,omitempty" name:"ConfigFileReleaseId"`

	// 配置文件Id
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateOrUpdateConfigFileAndReleaseResponse struct {
	*tchttp.BaseResponse
	Response *CreateOrUpdateConfigFileAndReleaseResponseParams `json:"Response"`
}

func (r *CreateOrUpdateConfigFileAndReleaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateOrUpdateConfigFileAndReleaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CreatePublicNetworkResult struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 客户端公网网络ID
	NetworkId *string `json:"NetworkId,omitnil,omitempty" name:"NetworkId"`
}

// Predefined struct for user
type CreateWafDomainsRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// WAF 防护域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

type CreateWafDomainsRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// WAF 防护域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

func (r *CreateWafDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWafDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Domains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateWafDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateWafDomainsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateWafDomainsResponse struct {
	*tchttp.BaseResponse
	Response *CreateWafDomainsResponseParams `json:"Response"`
}

func (r *CreateWafDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateWafDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CustomGuardrailAuthConfig struct {
	// <p>鉴权类型可取 none、api_key、hmac、oauth2。修改时省略已有凭据可继续使用。</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>api_key 模式的鉴权 Header 名，例如 X-Audit-Key 或 Authorization。需为有效 Header 名；不能使用 Content-Type、Accept 或 x-cngw-audit- 前缀的保留名称。不建议使用 Host、Content-Length 等会影响 HTTP 协议语义的头。</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>只读：是否已保存审核引擎鉴权密钥。不会返回密钥本身；修改时无需回传此字段。</p>
	HasApiKey *bool `json:"HasApiKey,omitnil,omitempty" name:"HasApiKey"`
}

type CustomGuardrailAuthConfigInput struct {
	// <p>鉴权类型可取 none、api_key、hmac、oauth2。修改时省略已有凭据可继续使用。</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>AuthType=api_key 时必填的有效 HTTP Header 名，例如 X-Audit-Key 或 Authorization；禁止协议保留头。AuthType=none 时不得填写。</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>AuthType=api_key 时必填，作为 Header 完整值原样发送；如需 Bearer，调用方自行填写前缀。修改时省略可沿用已保存密钥；不能用 HasApiKey 代替真实密钥。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`
}

type CustomGuardrailAuthConfigPatch struct {
	// <p>鉴权类型可取 none、api_key、hmac、oauth2。修改时省略已有凭据可继续使用。</p>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。AuthType=api_key 时必填的有效 HTTP Header 名，例如 X-Audit-Key 或 Authorization；禁止协议保留头。AuthType=none 时不得填写。</p>
	HeaderName *string `json:"HeaderName,omitnil,omitempty" name:"HeaderName"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。AuthType=api_key 时必填，作为 Header 完整值原样发送；如需 Bearer，调用方自行填写前缀。修改时省略可沿用已保存密钥；不能用 HasApiKey 代替真实密钥。</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>true 表示清除已保存密钥，不能与 ApiKey 同时传入。仅传 ClearApiKey=true 时同时切换为 none 并清空鉴权 Header；也可通过 AuthType=none 清除既有密钥。</p><p>修改时省略本字段保留原值。</p>
	ClearApiKey *bool `json:"ClearApiKey,omitnil,omitempty" name:"ClearApiKey"`
}

type CustomGuardrailBehaviorConfig struct {
	// <p>检测方向支持 input、output 和 both。</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>命中后的处理：block 执行阻断或符合条件的输出替换；observe 仅观察记录命中，不执行命中阻断或替换。创建默认 block。审核调用异常另由 FailureMode 处理，不应把 observe 当作所有故障无条件放行。</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>审核调用超时，单位毫秒，范围 50～5000，创建默认 500。不是整个模型生成/SSE 连接的总时长限制；流式多批次分别发生审核 HTTP 调用。应按引擎网络及处理耗时设置，示例中的 5000 是显式测试值，不是默认值。</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>审核服务和审核中转出错时均按本策略处理，open 放行，closed 拦截。</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBehaviorConfigInput struct {
	// <p>检测方向支持 input、output 和 both。</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>必填，observe 只观察记录，block 执行命中阻断或符合条件的输出替换。不再自动补默认值。审核异常另由 FailureMode 处理。</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>必填整数，50～5000 毫秒，0 无效且不再代表默认值。控制台初始显示 500，但 API 调用方仍须传入。这是每次审核 HTTP 调用的超时，不是整个模型生成或 SSE 连接时长。</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>审核服务和审核中转出错时均按本策略处理，open 放行，closed 拦截。</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBehaviorConfigPatch struct {
	// <p>检测方向支持 input、output 和 both。</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。必填，observe 只观察记录，block 执行命中阻断或符合条件的输出替换。不再自动补默认值。审核异常另由 FailureMode 处理。</p>
	HandleAction *string `json:"HandleAction,omitnil,omitempty" name:"HandleAction"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。必填整数，50～5000 毫秒，0 无效且不再代表默认值。控制台初始显示 500，但 API 调用方仍须传入。这是每次审核 HTTP 调用的超时，不是整个模型生成或 SSE 连接时长。</p>
	TimeoutMs *int64 `json:"TimeoutMs,omitnil,omitempty" name:"TimeoutMs"`

	// <p>审核服务和审核中转出错时均按本策略处理，open 放行，closed 拦截。</p>
	FailureMode *string `json:"FailureMode,omitnil,omitempty" name:"FailureMode"`
}

type CustomGuardrailBindableResource struct {
	// <p>业务资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>业务资源 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>业务资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>业务资源访问路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>数据面解析协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>该业务资源对应的全部 Kong Route ID，仅用于关联/排查；创建 Scope.Resources 时仍填业务 ResourceId。</p>
	RouteIds []*string `json:"RouteIds,omitnil,omitempty" name:"RouteIds"`

	// <p>对应任一 Route 是否被其他自定义护栏策略占用；查询时传 PolicyId 可排除自身占用。</p>
	Occupied *bool `json:"Occupied,omitnil,omitempty" name:"Occupied"`

	// <p>占用策略的可读名称及 ID，格式为 策略名称 (策略ID)，多个以逗号分隔；名称不可用时回退 ID，不应按此展示字段解析策略主键。</p>
	OccupiedBy *string `json:"OccupiedBy,omitnil,omitempty" name:"OccupiedBy"`

	// <p>资源当前是否可解析为受支持的绑定目标；与 Occupied 独立，选择时同时检查 Supported=true 且 Occupied=false。</p>
	Supported *bool `json:"Supported,omitnil,omitempty" name:"Supported"`

	// <p>不支持绑定的原因</p>
	UnsupportedReason *string `json:"UnsupportedReason,omitnil,omitempty" name:"UnsupportedReason"`
}

type CustomGuardrailCapabilityLimits struct {
	// <p>Header 白名单最大条数。</p>
	MaxHeaderAllowList *int64 `json:"MaxHeaderAllowList,omitnil,omitempty" name:"MaxHeaderAllowList"`

	// <p>单方向关键词最大条数。</p>
	MaxKeywordsPerDirection *int64 `json:"MaxKeywordsPerDirection,omitnil,omitempty" name:"MaxKeywordsPerDirection"`

	// <p>直接内联送审的 Body 上限，单位字节。</p>
	InlineBodyBytes *int64 `json:"InlineBodyBytes,omitnil,omitempty" name:"InlineBodyBytes"`

	// <p>可接受的请求 Body 上限，单位字节。</p>
	MaxAcceptedBodyBytes *int64 `json:"MaxAcceptedBodyBytes,omitnil,omitempty" name:"MaxAcceptedBodyBytes"`

	// <p>超大请求 Body 默认分片大小，单位字节。</p>
	TransferChunkBytes *int64 `json:"TransferChunkBytes,omitnil,omitempty" name:"TransferChunkBytes"`

	// <p>超大请求 Body 最大分片大小，单位字节。</p>
	MaxTransferChunkBytes *int64 `json:"MaxTransferChunkBytes,omitnil,omitempty" name:"MaxTransferChunkBytes"`

	// <p>分片传输目标最大分片数。</p>
	TransferTargetMaxChunks *int64 `json:"TransferTargetMaxChunks,omitnil,omitempty" name:"TransferTargetMaxChunks"`

	// <p>普通响应审核最大 Body 大小，单位字节。</p>
	MaxResponseBodyBytes *int64 `json:"MaxResponseBodyBytes,omitnil,omitempty" name:"MaxResponseBodyBytes"`

	// <p>单个流式事件最大字节数，单位字节。</p>
	MaxStreamEventBytes *int64 `json:"MaxStreamEventBytes,omitnil,omitempty" name:"MaxStreamEventBytes"`

	// <p>单数据面实例 Stream Relay 默认并发槽位。</p>
	StreamRelayMaxConcurrentRequests *int64 `json:"StreamRelayMaxConcurrentRequests,omitnil,omitempty" name:"StreamRelayMaxConcurrentRequests"`

	// <p>审核超时最小值，单位毫秒。</p>
	MinTimeoutMs *int64 `json:"MinTimeoutMs,omitnil,omitempty" name:"MinTimeoutMs"`

	// <p>审核超时最大值，单位毫秒。</p>
	MaxTimeoutMs *int64 `json:"MaxTimeoutMs,omitnil,omitempty" name:"MaxTimeoutMs"`

	// <p>审核超时默认值，单位毫秒。</p>
	DefaultTimeoutMs *int64 `json:"DefaultTimeoutMs,omitnil,omitempty" name:"DefaultTimeoutMs"`
}

type CustomGuardrailDecisionConfig struct {
	// <p>已保存的判定模式。新配置仅支持 field_mapping；存量策略可能返回 standard_v2，查询、删除或停用不要求迁移，修改判定配置或重新启用前必须迁移。</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>必须显式填写 default 或 response。default 使用 BlockMessage；response 使用 FieldMapping.MessageFieldPath 读取提示，值缺失或不合法时回退默认文案。default 时 BlockMessage 必填，response 时 MessageFieldPath 必填。</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>本策略默认/兜底拦截提示，最长 512 个字符。未配置或为空时使用系统按请求语言选择的默认提示；不是替换后的业务响应 Body。</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>是否允许输出内容替换，省略为 false。开启且配置 RewriteFieldPath 后，输出审核响应只要存在该字段就优先 replace，不要求 HitFieldPath/HitValue 命中，也不要求引擎 decision=replace；替换字段不存在才按命中规则处理。输入永不替换；observe 只记录、不阻断或替换。非法替换正文是审核异常。流式仅替换当前未发送批次，不可撤回已发送内容。</p>
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`

	// <p>自定义模式必填的响应字段映射。HitFieldPath 和 HitValue 必填。输出启用替换且替换字段存在时优先 replace；否则要求命中字段存在且为有效同类型标量，值相等时 block，不相等时 allow。缺失或非法命中字段属于无效审核响应，不能等同于安全放行。</p>
	FieldMapping *CustomGuardrailFieldMapping `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`
}

type CustomGuardrailDecisionConfigInput struct {
	// <p>仅支持 field_mapping（自定义字段映射），必须显式填写；不允许 standard_v2、空字符串或 null。只决定如何解析审核响应，网关送审请求仍使用统一 Schema 2.0 封装。</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>必须显式填写 default 或 response。default 使用 BlockMessage；response 使用 FieldMapping.MessageFieldPath 读取提示，值缺失或不合法时回退默认文案。default 时 BlockMessage 必填，response 时 MessageFieldPath 必填。</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>自定义模式必填的响应字段映射。HitFieldPath 和 HitValue 必填。输出启用替换且替换字段存在时优先 replace；否则要求命中字段存在且为有效同类型标量，值相等时 block，不相等时 allow。缺失或非法命中字段属于无效审核响应，不能等同于安全放行。</p>
	FieldMapping *CustomGuardrailFieldMappingInput `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`

	// <p>默认/兜底拦截提示，长度 1～512 字符，不是替换 Body。BlockMessageMode=default 时必填且不能为空白；创建/草稿测试使用 response 模式时可省略，后端补充系统兜底提示。修改时省略保留原值，显式空值不用于清空文案。</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>是否允许输出内容替换，省略为 false。开启且配置 RewriteFieldPath 后，输出审核响应只要存在该字段就优先 replace，不要求 HitFieldPath/HitValue 命中，也不要求引擎 decision=replace；替换字段不存在才按命中规则处理。输入永不替换；observe 只记录、不阻断或替换。非法替换正文是审核异常。流式仅替换当前未发送批次，不可撤回已发送内容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`
}

type CustomGuardrailDecisionConfigPatch struct {
	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。仅支持 field_mapping（自定义字段映射），必须显式填写；不允许 standard_v2、空字符串或 null。只决定如何解析审核响应，网关送审请求仍使用统一 Schema 2.0 封装。</p>
	ContractMode *string `json:"ContractMode,omitnil,omitempty" name:"ContractMode"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。必须显式填写 default 或 response。default 使用 BlockMessage；response 使用 FieldMapping.MessageFieldPath 读取提示，值缺失或不合法时回退默认文案。default 时 BlockMessage 必填，response 时 MessageFieldPath 必填。</p>
	BlockMessageMode *string `json:"BlockMessageMode,omitnil,omitempty" name:"BlockMessageMode"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。默认/兜底拦截提示，长度 1～512 字符，不是替换 Body。BlockMessageMode=default 时必填且不能为空白；创建/草稿测试使用 response 模式时可省略，后端补充系统兜底提示。修改时省略保留原值，显式空值不用于清空文案。</p>
	BlockMessage *string `json:"BlockMessage,omitnil,omitempty" name:"BlockMessage"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。是否允许输出内容替换，省略为 false。开启且配置 RewriteFieldPath 后，输出审核响应只要存在该字段就优先 replace，不要求 HitFieldPath/HitValue 命中，也不要求引擎 decision=replace；替换字段不存在才按命中规则处理。输入永不替换；observe 只记录、不阻断或替换。非法替换正文是审核异常。流式仅替换当前未发送批次，不可撤回已发送内容。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RewriteEnabled *bool `json:"RewriteEnabled,omitnil,omitempty" name:"RewriteEnabled"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。自定义模式必填的响应字段映射。HitFieldPath 和 HitValue 必填。输出启用替换且替换字段存在时优先 replace；否则要求命中字段存在且为有效同类型标量，值相等时 block，不相等时 allow。缺失或非法命中字段属于无效审核响应，不能等同于安全放行。</p>
	FieldMapping *CustomGuardrailFieldMappingPatch `json:"FieldMapping,omitnil,omitempty" name:"FieldMapping"`
}

type CustomGuardrailFieldMapping struct {
	// <p>必填。命中字段的点分隔对象路径，例如 decision 或 result.blocked；不支持数组下标、JSONPath 或通配符。</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>必填，API 类型为 string。可填写 JSON 字符串、数字或布尔标量文本，也接受 block 等非空普通文本并规范化为 JSON 字符串。示例：block 或 "block" 匹配字符串，true 匹配布尔值，0 匹配数字。null、对象、数组和空白文本不支持；类型不同不视为普通未命中。</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>BlockMessageMode=response 时必填，例如 message 或 result.message；读取结果应为 1～512 字符的字符串，否则使用兜底文案。</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>RewriteEnabled=true 时必填，例如 content.body；仅输出审核读取。字段存在即优先 replace，与命中值是否相等无关。JSON 替换值应是完整业务 JSON；SSE 必须是以空行结束的完整事件文本，替换当前未发送的 event_batch，不是整个流或某个 TCP chunk。输入不替换。</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFieldMappingInput struct {
	// <p>必填。命中字段的点分隔对象路径，例如 decision 或 result.blocked；不支持数组下标、JSONPath 或通配符。</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>必填，API 类型为 string。可填写 JSON 字符串、数字或布尔标量文本，也接受 block 等非空普通文本并规范化为 JSON 字符串。示例：block 或 "block" 匹配字符串，true 匹配布尔值，0 匹配数字。null、对象、数组和空白文本不支持；类型不同不视为普通未命中。</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>BlockMessageMode=response 时必填，例如 message 或 result.message；读取结果应为 1～512 字符的字符串，否则使用兜底文案。</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>RewriteEnabled=true 时必填，例如 content.body；仅输出审核读取。字段存在即优先 replace，与命中值是否相等无关。JSON 替换值应是完整业务 JSON；SSE 必须是以空行结束的完整事件文本，替换当前未发送的 event_batch，不是整个流或某个 TCP chunk。输入不替换。</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFieldMappingPatch struct {
	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。必填。命中字段的点分隔对象路径，例如 decision 或 result.blocked；不支持数组下标、JSONPath 或通配符。</p>
	HitFieldPath *string `json:"HitFieldPath,omitnil,omitempty" name:"HitFieldPath"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。必填，API 类型为 string。可填写 JSON 字符串、数字或布尔标量文本，也接受 block 等非空普通文本并规范化为 JSON 字符串。示例：block 或 "block" 匹配字符串，true 匹配布尔值，0 匹配数字。null、对象、数组和空白文本不支持；类型不同不视为普通未命中。</p>
	HitValue *string `json:"HitValue,omitnil,omitempty" name:"HitValue"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。BlockMessageMode=response 时必填，例如 message 或 result.message；读取结果应为 1～512 字符的字符串，否则使用兜底文案。</p>
	MessageFieldPath *string `json:"MessageFieldPath,omitnil,omitempty" name:"MessageFieldPath"`

	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。RewriteEnabled=true 时必填，例如 content.body；仅输出审核读取。字段存在即优先 replace，与命中值是否相等无关。JSON 替换值应是完整业务 JSON；SSE 必须是以空行结束的完整事件文本，替换当前未发送的 event_batch，不是整个流或某个 TCP chunk。输入不替换。</p>
	RewriteFieldPath *string `json:"RewriteFieldPath,omitnil,omitempty" name:"RewriteFieldPath"`
}

type CustomGuardrailFilterConfig struct {
	// <p>请求方向的流式筛选：all 全部（创建默认）、streaming 流式、non_streaming 非流式。依据请求的流式意图/协议识别；无法可靠判别时保守保留送审资格，不应依赖该字段实现强隔离。</p>
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>响应方向的流式筛选：all 全部（创建默认）、streaming 仅流式、non_streaming 仅非流式。开启输出审核并选择 streaming 可用于 SSE 响应审核。此字段不设置窗口大小或分片步长。</p>
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>请求送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤；非空时按 KeywordMatchMode 满足条件才送审，不是本地违禁词阻断列表。</p>
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>响应送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤。流式审核按增量审核单元执行筛选，不代表等待完整响应后统一判断。</p>
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>关键词匹配方式：any 任一关键词命中（创建默认）；all 所有关键词命中。按文本字面子串匹配，不是正则表达式。</p>
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>关键词匹配是否区分大小写，创建默认 false。</p>
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>是否启用送审采样，创建默认 false（不按采样率跳过）。采样与方向、流式、关键词过滤叠加；开启低比例采样会使未抽中的内容不送审。</p>
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>请求送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。0 不抽取，1 全量，0.1 表示 10%，不是填写整数 10。</p>
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>响应送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。同一请求响应流保持一致的采样选择，不是对每个 SSE 网络 chunk 独立抽样。</p>
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailFilterConfigInput struct {
	// <p>请求方向的流式筛选：all 全部（创建默认）、streaming 流式、non_streaming 非流式。依据请求的流式意图/协议识别；无法可靠判别时保守保留送审资格，不应依赖该字段实现强隔离。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>响应方向的流式筛选：all 全部（创建默认）、streaming 仅流式、non_streaming 仅非流式。开启输出审核并选择 streaming 可用于 SSE 响应审核。此字段不设置窗口大小或分片步长。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>请求送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤；非空时按 KeywordMatchMode 满足条件才送审，不是本地违禁词阻断列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>响应送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤。流式审核按增量审核单元执行筛选，不代表等待完整响应后统一判断。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>关键词匹配方式：any 任一关键词命中（创建默认）；all 所有关键词命中。按文本字面子串匹配，不是正则表达式。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>关键词匹配是否区分大小写，创建默认 false。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>是否启用送审采样，创建默认 false（不按采样率跳过）。采样与方向、流式、关键词过滤叠加；开启低比例采样会使未抽中的内容不送审。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>请求送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。0 不抽取，1 全量，0.1 表示 10%，不是填写整数 10。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>响应送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。同一请求响应流保持一致的采样选择，不是对每个 SSE 网络 chunk 独立抽样。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailFilterConfigPatch struct {
	// <p>请求方向的流式筛选：all 全部（创建默认）、streaming 流式、non_streaming 非流式。依据请求的流式意图/协议识别；无法可靠判别时保守保留送审资格，不应依赖该字段实现强隔离。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestStreamMode *string `json:"RequestStreamMode,omitnil,omitempty" name:"RequestStreamMode"`

	// <p>响应方向的流式筛选：all 全部（创建默认）、streaming 仅流式、non_streaming 仅非流式。开启输出审核并选择 streaming 可用于 SSE 响应审核。此字段不设置窗口大小或分片步长。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseStreamMode *string `json:"ResponseStreamMode,omitnil,omitempty" name:"ResponseStreamMode"`

	// <p>请求送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤；非空时按 KeywordMatchMode 满足条件才送审，不是本地违禁词阻断列表。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestKeywords []*string `json:"RequestKeywords,omitnil,omitempty" name:"RequestKeywords"`

	// <p>响应送审触发关键词；最多 64 项，每项非空且最长 128 字符。默认 [] 不按关键词过滤。流式审核按增量审核单元执行筛选，不代表等待完整响应后统一判断。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseKeywords []*string `json:"ResponseKeywords,omitnil,omitempty" name:"ResponseKeywords"`

	// <p>关键词匹配方式：any 任一关键词命中（创建默认）；all 所有关键词命中。按文本字面子串匹配，不是正则表达式。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeywordMatchMode *string `json:"KeywordMatchMode,omitnil,omitempty" name:"KeywordMatchMode"`

	// <p>关键词匹配是否区分大小写，创建默认 false。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	KeywordCaseSensitive *bool `json:"KeywordCaseSensitive,omitnil,omitempty" name:"KeywordCaseSensitive"`

	// <p>是否启用送审采样，创建默认 false（不按采样率跳过）。采样与方向、流式、关键词过滤叠加；开启低比例采样会使未抽中的内容不送审。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SamplingEnabled *bool `json:"SamplingEnabled,omitnil,omitempty" name:"SamplingEnabled"`

	// <p>请求送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。0 不抽取，1 全量，0.1 表示 10%，不是填写整数 10。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	RequestSamplingRate *float64 `json:"RequestSamplingRate,omitnil,omitempty" name:"RequestSamplingRate"`

	// <p>响应送审采样比例，范围 0～1，创建默认 1；SamplingEnabled=true 时使用。同一请求响应流保持一致的采样选择，不是对每个 SSE 网络 chunk 独立抽样。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ResponseSamplingRate *float64 `json:"ResponseSamplingRate,omitnil,omitempty" name:"ResponseSamplingRate"`
}

type CustomGuardrailHit struct {
	// <p>业务网关请求 ID；不是本次云 API 响应的 RequestId。流式同一业务请求可产生多条审核记录。</p>
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`

	// <p>审核记录 Unix 毫秒级时间戳；注意查询入参 StartTime/EndTime 为秒级。</p>
	Timestamp *int64 `json:"Timestamp,omitnil,omitempty" name:"Timestamp"`

	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>策略名称</p>
	PolicyName *string `json:"PolicyName,omitnil,omitempty" name:"PolicyName"`

	// <p>业务资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>业务资源 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>Kong Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>业务协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>审核方向：request 或 response</p>
	Direction *string `json:"Direction,omitnil,omitempty" name:"Direction"`

	// <p>是否为流式审核</p>
	Streaming *bool `json:"Streaming,omitnil,omitempty" name:"Streaming"`

	// <p>该审核单元是否标记为最终单元；不是是否命中/是否连接正常结束的判断依据。</p>
	Final *bool `json:"Final,omitnil,omitempty" name:"Final"`

	// <p>归一化后的审核判定，可能为 allow、block、replace、error；不是原始自定义字段的任意值。观察模式仍可记录命中判定。</p>
	Decision *string `json:"Decision,omitnil,omitempty" name:"Decision"`

	// <p>策略配置动作</p>
	ConfiguredAction *string `json:"ConfiguredAction,omitnil,omitempty" name:"ConfiguredAction"`

	// <p>该审核记录的策略处理结果，如 allow、block、replace、error。需与 Decision、ConfiguredAction、ErrorCode 联合分析；记录不等于客户端已成功收到全部响应。</p>
	EffectiveAction *string `json:"EffectiveAction,omitnil,omitempty" name:"EffectiveAction"`

	// <p>内容是否被改写</p>
	Rewritten *bool `json:"Rewritten,omitnil,omitempty" name:"Rewritten"`

	// <p>请求或响应是否被拦截</p>
	Blocked *bool `json:"Blocked,omitnil,omitempty" name:"Blocked"`

	// <p>本审核记录是否因失败放行发生降级；为 true 时不能认为内容已经审核通过。</p>
	Downgraded *bool `json:"Downgraded,omitnil,omitempty" name:"Downgraded"`

	// <p>审核服务 HTTP 状态码</p>
	ProviderStatusCode *int64 `json:"ProviderStatusCode,omitnil,omitempty" name:"ProviderStatusCode"`

	// <p>该审核调用耗时，单位毫秒，可含小数；不是完整模型请求时长或客户端首字延迟。</p>
	LatencyMs *float64 `json:"LatencyMs,omitnil,omitempty" name:"LatencyMs"`

	// <p>稳定错误码</p>
	ErrorCode *string `json:"ErrorCode,omitnil,omitempty" name:"ErrorCode"`

	// <p>审核原因或错误摘要</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type CustomGuardrailHitFilter struct {
	// <p>支持 PolicyId、Direction、Decision、EffectiveAction、ResourceType、ResourceId、Protocol、RouteId、RequestId、ErrorCode。Direction 使用 request/response；Protocol 应使用实际审核日志中的协议名，如 mcp-streamable-http。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>每个过滤项仅支持一个非空字符串值，不支持同一项多值 OR；不同过滤项之间为 AND。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type CustomGuardrailPolicy struct {
	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>策略名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>策略描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>策略期望启用状态；实际生效还需检查 EffectiveEnabled 和 SyncStatus。</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>当前控制面计算值：Enabled=true 且 SyncStatus=synced 时为 true。不代表一次真实业务请求已通过审核，也不替代 DP 同步/链路验证。</p>
	EffectiveEnabled *bool `json:"EffectiveEnabled,omitnil,omitempty" name:"EffectiveEnabled"`

	// <p>审核服务配置</p>
	ServiceConfig *CustomGuardrailServiceConfig `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核引擎鉴权的脱敏视图，仅返回鉴权类型、Header 名和密钥存在状态，不返回 ApiKey。</p>
	AuthConfig *CustomGuardrailAuthConfig `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>审核响应判定配置</p>
	DecisionConfig *CustomGuardrailDecisionConfig `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>处理行为配置</p>
	BehaviorConfig *CustomGuardrailBehaviorConfig `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>过滤与采样配置</p>
	FilterConfig *CustomGuardrailFilterConfig `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>生效范围</p>
	Scope *CustomGuardrailScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>业务资源到 Kong Route 的绑定及插件投影信息，一个业务资源可能对应多个 Route。</p>
	Bindings []*CustomGuardrailPolicyBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>同步状态：pending 待同步，synced 已完成本次配置同步，partial 部分失败，failed 失败。需结合 FailedResources/SyncError；synced 不等于已完成所有数据面实例的业务端到端验证。</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>配置同步错误摘要，无错误时可能省略。</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最后修改时间</p>
	ModificationTime *string `json:"ModificationTime,omitnil,omitempty" name:"ModificationTime"`
}

type CustomGuardrailPolicyBinding struct {
	// <p>业务资源类型</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>业务资源 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>业务资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>资源访问路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>数据面解析协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>底层 Kong Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>绑定 Route 上的 cngw-ai-custom-guardrail 插件实例 ID；未投影、禁用或同步失败时可能不存在。</p>
	PluginId *string `json:"PluginId,omitnil,omitempty" name:"PluginId"`

	// <p>同步状态：pending 待同步，synced 已完成本次配置同步，partial 部分失败，failed 失败。需结合 FailedResources/SyncError；synced 不等于已完成所有数据面实例的业务端到端验证。</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>最近一次同步错误摘要</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`
}

type CustomGuardrailPolicyFilter struct {
	// <p>过滤字段：Enabled、Direction、HandleAction、BindType、SyncStatus；名称区分大小写。Direction 使用 input/output/both。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>至少一个字符串值；同一过滤项内多个值为 OR，不同过滤项之间为 AND。例如 Enabled 的值为字符串 "true"，不是布尔值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type CustomGuardrailResourceRef struct {
	// <p>被审核的业务资源类型：model_api 模型 API；mcp_server MCP Server（当前支持 Streamable HTTP）；agent_api Agent API（当前支持 A2A）。</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>上述类型的管控业务资源 ID，可从 DescribeAIGWCustomGuardrailBindableResources 获取；不是审核引擎 ServiceId，也不是 Kong RouteId。请原样使用接口返回 ID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type CustomGuardrailResourceRefInput struct {
	// <p>被审核的业务资源类型：model_api 模型 API；mcp_server MCP Server（当前支持 Streamable HTTP）；agent_api Agent API（当前支持 A2A）。</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>上述类型的管控业务资源 ID，可从 DescribeAIGWCustomGuardrailBindableResources 获取；不是审核引擎 ServiceId，也不是 Kong RouteId。请原样使用接口返回 ID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type CustomGuardrailScope struct {
	// <p>绑定方式：resource 显式指定业务资源；global 覆盖网关中当前支持的业务资源，由平台关联到其 Kong Route，并随受支持的资源变更协调绑定。不是创建一个独立的 Kong global 插件。相同 Route 不能同时被多个自定义护栏策略占用。</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>BindType=resource 时必填，1～200 个资源，ResourceType/ResourceId 组合不得重复；global 时不应填写资源或传 []。Modify 传入 Scope 时替换整个范围，不是增量追加。暂不纳入 Dify/Custom Agent 和 Legacy SSE MCP。</p>
	Resources []*CustomGuardrailResourceRef `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type CustomGuardrailScopeInput struct {
	// <p>绑定方式：resource 显式指定业务资源；global 覆盖网关中当前支持的业务资源，由平台关联到其 Kong Route，并随受支持的资源变更协调绑定。不是创建一个独立的 Kong global 插件。相同 Route 不能同时被多个自定义护栏策略占用。</p>
	BindType *string `json:"BindType,omitnil,omitempty" name:"BindType"`

	// <p>BindType=resource 时必填，1～200 个资源，ResourceType/ResourceId 组合不得重复；global 时不应填写资源或传 []。Modify 传入 Scope 时替换整个范围，不是增量追加。暂不纳入 Dify/Custom Agent 和 Legacy SSE MCP。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Resources []*CustomGuardrailResourceRefInput `json:"Resources,omitnil,omitempty" name:"Resources"`
}

type CustomGuardrailServiceConfig struct {
	// <p>审核服务地址来源：manual 手动填写完整 URL，service 引用本网关服务管理中的 Kong Service。二者互斥；创建时按接口要求显式传入。</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>AddressMode=service 时必填。填写审核引擎对应的 Kong Service ID，不是被审核的模型 API、MCP Server 或 Agent API ID。按该服务的 protocol、host、port、path 拼出审核 URL；直接请求该 URL，不是经过该服务的网关 Route，也不会自动继承其 Route 插件或业务鉴权。manual 模式不得填写。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>AddressMode=manual 时必填，审核引擎接受 POST 的 HTTP/HTTPS 完整 URL，例如 https://audit.example.com/v2/audit；路径以实际引擎为准，不会自动补 /v2/audit。service 模式不得填写。请填写 URL 原文，不要粘贴 Markdown 链接。</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>是否校验审核引擎 HTTPS 证书，创建默认 true；仅影响审核 HTTP 调用，不是客户端访问网关的 TLS 设置。</p>
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>是否把原业务请求的完整 Query 字符串写入送审包，创建默认 false。开启可能把 Query 中的凭据或个人信息传给审核服务，须确认接收方可信；不是审核服务 URL 自身的 Query 开关。</p>
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>允许额外写入送审包的原始 HTTP Header 名称，最多 64 项，每项最长 128 字节；名称不区分大小写，默认 []。内置保留 content-type、accept、mcp-protocol-version、a2a-version；Authorization、Cookie、API Key、MCP 会话标识和内部 Relay 等受限头不会因加入本列表而放行。审核服务自身的鉴权请使用 AuthConfig。</p>
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailServiceConfigInput struct {
	// <p>审核服务地址来源，必须显式选择 service（已有服务）或 manual（手动 URL）；不得省略、为空或 null。service 时 ServiceId 必填，manual 时 Endpoint 必填，两种地址互斥。</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>AddressMode=service 时必填。填写审核引擎对应的 Kong Service ID，不是被审核的模型 API、MCP Server 或 Agent API ID。按该服务的 protocol、host、port、path 拼出审核 URL；直接请求该 URL，不是经过该服务的网关 Route，也不会自动继承其 Route 插件或业务鉴权。manual 模式不得填写。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>AddressMode=manual 时必填，审核引擎接受 POST 的 HTTP/HTTPS 完整 URL，例如 https://audit.example.com/v2/audit；路径以实际引擎为准，不会自动补 /v2/audit。service 模式不得填写。请填写 URL 原文，不要粘贴 Markdown 链接。</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>是否校验审核引擎 HTTPS 证书，创建默认 true；仅影响审核 HTTP 调用，不是客户端访问网关的 TLS 设置。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>是否把原业务请求的完整 Query 字符串写入送审包，创建默认 false。开启可能把 Query 中的凭据或个人信息传给审核服务，须确认接收方可信；不是审核服务 URL 自身的 Query 开关。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>允许额外写入送审包的原始 HTTP Header 名称，最多 64 项，每项最长 128 字节；名称不区分大小写，默认 []。内置保留 content-type、accept、mcp-protocol-version、a2a-version；Authorization、Cookie、API Key、MCP 会话标识和内部 Relay 等受限头不会因加入本列表而放行。审核服务自身的鉴权请使用 AuthConfig。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailServiceConfigPatch struct {
	// <p>局部更新：省略本字段保留原值；显式填写须满足枚举及条件必填约束。审核服务地址来源，必须显式选择 service（已有服务）或 manual（手动 URL）；不得省略、为空或 null。service 时 ServiceId 必填，manual 时 Endpoint 必填，两种地址互斥。</p>
	AddressMode *string `json:"AddressMode,omitnil,omitempty" name:"AddressMode"`

	// <p>AddressMode=service 时必填。填写审核引擎对应的 Kong Service ID，不是被审核的模型 API、MCP Server 或 Agent API ID。按该服务的 protocol、host、port、path 拼出审核 URL；直接请求该 URL，不是经过该服务的网关 Route，也不会自动继承其 Route 插件或业务鉴权。manual 模式不得填写。</p><p>修改时省略本字段保留原值。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>AddressMode=manual 时必填，审核引擎接受 POST 的 HTTP/HTTPS 完整 URL，例如 https://audit.example.com/v2/audit；路径以实际引擎为准，不会自动补 /v2/audit。service 模式不得填写。请填写 URL 原文，不要粘贴 Markdown 链接。</p><p>修改时省略本字段保留原值。</p>
	Endpoint *string `json:"Endpoint,omitnil,omitempty" name:"Endpoint"`

	// <p>是否校验审核引擎 HTTPS 证书，创建默认 true；仅影响审核 HTTP 调用，不是客户端访问网关的 TLS 设置。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SSLVerify *bool `json:"SSLVerify,omitnil,omitempty" name:"SSLVerify"`

	// <p>是否把原业务请求的完整 Query 字符串写入送审包，创建默认 false。开启可能把 Query 中的凭据或个人信息传给审核服务，须确认接收方可信；不是审核服务 URL 自身的 Query 开关。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	QueryPassthroughEnabled *bool `json:"QueryPassthroughEnabled,omitnil,omitempty" name:"QueryPassthroughEnabled"`

	// <p>允许额外写入送审包的原始 HTTP Header 名称，最多 64 项，每项最长 128 字节；名称不区分大小写，默认 []。内置保留 content-type、accept、mcp-protocol-version、a2a-version；Authorization、Cookie、API Key、MCP 会话标识和内部 Relay 等受限头不会因加入本列表而放行。审核服务自身的鉴权请使用 AuthConfig。</p><p>修改时省略本字段保留原值。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HeaderAllowList []*string `json:"HeaderAllowList,omitnil,omitempty" name:"HeaderAllowList"`
}

type CustomGuardrailSyncFailure struct {
	// <p>资源类型；策略级错误时为 policy</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源 ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>底层 Kong Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>错误摘要</p>
	Error *string `json:"Error,omitnil,omitempty" name:"Error"`
}

type DefaultKongRoute struct {
	// <p>服务名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>服务ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>HTTP Method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>Http Path</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`
}

// Predefined struct for user
type DeleteAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

type DeleteAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

func (r *DeleteAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DeleteAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *DeleteAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteAIGWCustomGuardrailPolicyResult struct {
	// <p>是否完成插件投影清理并删除策略。false 时策略保留供重试，应检查 FailedResources。</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>投影清理失败的业务资源</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`
}

// Predefined struct for user
type DeleteAutoScalerResourceStrategyRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`
}

type DeleteAutoScalerResourceStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`
}

func (r *DeleteAutoScalerResourceStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoScalerResourceStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAutoScalerResourceStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAutoScalerResourceStrategyResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAutoScalerResourceStrategyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAutoScalerResourceStrategyResponseParams `json:"Response"`
}

func (r *DeleteAutoScalerResourceStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAutoScalerResourceStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCORSRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

type DeleteCloudNativeAPIGatewayCORSRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

func (r *DeleteCloudNativeAPIGatewayCORSRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCORSRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayCORSRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCORSResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayCORSResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayCORSResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayCORSResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCORSResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCanaryRuleRequestParams struct {
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 优先级列表，如果配置了此参数，将以此参数为准，忽略Priority参数
	PriorityList []*int64 `json:"PriorityList,omitnil,omitempty" name:"PriorityList"`
}

type DeleteCloudNativeAPIGatewayCanaryRuleRequest struct {
	*tchttp.BaseRequest
	
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 优先级
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 优先级列表，如果配置了此参数，将以此参数为准，忽略Priority参数
	PriorityList []*int64 `json:"PriorityList,omitnil,omitempty" name:"PriorityList"`
}

func (r *DeleteCloudNativeAPIGatewayCanaryRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCanaryRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceId")
	delete(f, "Priority")
	delete(f, "PriorityList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayCanaryRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCanaryRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayCanaryRuleResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayCanaryRuleResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayCanaryRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCanaryRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCertificateRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteCloudNativeAPIGatewayCertificateRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteCloudNativeAPIGatewayCertificateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCertificateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayCertificateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayCertificateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayCertificateResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayCertificateResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayCertificateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayCertificateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者组ID
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者组ID
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "OperationSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者ID
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者ID
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	delete(f, "OperationSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

type DeleteCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

func (r *DeleteCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型 API ID，全局唯一标识。
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型 API ID，全局唯一标识。
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型服务 ID，全局唯一标识。
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type DeleteCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型服务 ID，全局唯一标识。
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayPublicNetworkRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id，kong类型时必填
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 公网类型
	// - IPV4 （默认值）
	// - IPV6
	InternetAddressVersion *string `json:"InternetAddressVersion,omitnil,omitempty" name:"InternetAddressVersion"`

	// 公网ip，存在多个公网时必填
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`
}

type DeleteCloudNativeAPIGatewayPublicNetworkRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id，kong类型时必填
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 公网类型
	// - IPV4 （默认值）
	// - IPV6
	InternetAddressVersion *string `json:"InternetAddressVersion,omitnil,omitempty" name:"InternetAddressVersion"`

	// 公网ip，存在多个公网时必填
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`
}

func (r *DeleteCloudNativeAPIGatewayPublicNetworkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayPublicNetworkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "InternetAddressVersion")
	delete(f, "Vip")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayPublicNetworkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayPublicNetworkResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayPublicNetworkResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayPublicNetworkResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayPublicNetworkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayPublicNetworkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 是否删除实例关联的 CLS 日志主题。
	DeleteClsTopic *bool `json:"DeleteClsTopic,omitnil,omitempty" name:"DeleteClsTopic"`
}

type DeleteCloudNativeAPIGatewayRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 是否删除实例关联的 CLS 日志主题。
	DeleteClsTopic *bool `json:"DeleteClsTopic,omitnil,omitempty" name:"DeleteClsTopic"`
}

func (r *DeleteCloudNativeAPIGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "DeleteClsTopic")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayResponseParams struct {
	// 删除云原生API网关实例响应结果。
	Result *DeleteCloudNativeAPIGatewayResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteCloudNativeAPIGatewayResult struct {
	// <p>云原生网关ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>云原生网关状态。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayRouteRateLimitRequestParams struct {
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由Id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteCloudNativeAPIGatewayRouteRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由Id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteCloudNativeAPIGatewayRouteRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayRouteRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayRouteRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayRouteRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayRouteRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayRouteRateLimitResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayRouteRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayRouteRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayRouteRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由的ID或名字，不支持名称“未命名”
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DeleteCloudNativeAPIGatewayRouteRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由的ID或名字，不支持名称“未命名”
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DeleteCloudNativeAPIGatewayRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayRouteResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayRouteResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayRouteResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DeleteCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DeleteCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayServiceRateLimitRequestParams struct {
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DeleteCloudNativeAPIGatewayServiceRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DeleteCloudNativeAPIGatewayServiceRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayServiceRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayServiceRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayServiceRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayServiceRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayServiceRateLimitResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayServiceRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayServiceRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayServiceRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字，服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 是否同步删除服务上绑定的路由
	DeleteRoutes *bool `json:"DeleteRoutes,omitnil,omitempty" name:"DeleteRoutes"`
}

type DeleteCloudNativeAPIGatewayServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字，服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 是否同步删除服务上绑定的路由
	DeleteRoutes *bool `json:"DeleteRoutes,omitnil,omitempty" name:"DeleteRoutes"`
}

func (r *DeleteCloudNativeAPIGatewayServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "DeleteRoutes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayServiceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayServiceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayServiceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFileGroupRequestParams struct {
	// tse 实例 id。	
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`
}

type DeleteConfigFileGroupRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例 id。	
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`
}

func (r *DeleteConfigFileGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFileGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigFileGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFileGroupResponseParams struct {
	// 是否删除成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigFileGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigFileGroupResponseParams `json:"Response"`
}

func (r *DeleteConfigFileGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFileGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFileReleasesRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 待删除配置发布详情
	ConfigFileReleases []*ConfigFileReleaseDeletion `json:"ConfigFileReleases,omitnil,omitempty" name:"ConfigFileReleases"`
}

type DeleteConfigFileReleasesRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 待删除配置发布详情
	ConfigFileReleases []*ConfigFileReleaseDeletion `json:"ConfigFileReleases,omitnil,omitempty" name:"ConfigFileReleases"`
}

func (r *DeleteConfigFileReleasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFileReleasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFileReleases")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigFileReleasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFileReleasesResponseParams struct {
	// 删除配置发布结果
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigFileReleasesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigFileReleasesResponseParams `json:"Response"`
}

func (r *DeleteConfigFileReleasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFileReleasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFilesRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteConfigFilesRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteConfigFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "Name")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteConfigFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteConfigFilesResponseParams struct {
	// 修改是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteConfigFilesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteConfigFilesResponseParams `json:"Response"`
}

func (r *DeleteConfigFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteConfigFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEngineRequestParams struct {
	// 引擎实例 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DeleteEngineRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例 ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DeleteEngineRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEngineRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteEngineRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteEngineResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteEngineResponse struct {
	*tchttp.BaseResponse
	Response *DeleteEngineResponseParams `json:"Response"`
}

func (r *DeleteEngineResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteEngineResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceAliasesRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名列表
	GovernanceAliases []*GovernanceAlias `json:"GovernanceAliases,omitnil,omitempty" name:"GovernanceAliases"`
}

type DeleteGovernanceAliasesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名列表
	GovernanceAliases []*GovernanceAlias `json:"GovernanceAliases,omitnil,omitempty" name:"GovernanceAliases"`
}

func (r *DeleteGovernanceAliasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceAliasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceAliases")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceAliasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceAliasesResponseParams struct {
	// 创建是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceAliasesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceAliasesResponseParams `json:"Response"`
}

func (r *DeleteGovernanceAliasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceAliasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceInstancesByHostRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 要删除的服务实例信息。
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

type DeleteGovernanceInstancesByHostRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 要删除的服务实例信息。
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

func (r *DeleteGovernanceInstancesByHostRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceInstancesByHostRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceInstances")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceInstancesByHostRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceInstancesByHostResponseParams struct {
	// 操作是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceInstancesByHostResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceInstancesByHostResponseParams `json:"Response"`
}

func (r *DeleteGovernanceInstancesByHostResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceInstancesByHostResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceInstancesRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 要删除的服务实例信息。
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

type DeleteGovernanceInstancesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 要删除的服务实例信息。
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

func (r *DeleteGovernanceInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceInstances")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceInstancesResponseParams struct {
	// 操作是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceInstancesResponseParams `json:"Response"`
}

func (r *DeleteGovernanceInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteGovernanceLaneGroup struct {
	// 泳道名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 泳道组ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 泳道入口服务列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrafficEntries []*LaneTrafficEntry `json:"TrafficEntries,omitnil,omitempty" name:"TrafficEntries"`

	// 泳道服务列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Destinations []*GovernanceServiceDestination `json:"Destinations,omitnil,omitempty" name:"Destinations"`

	// 泳道组描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 规则内容摘要
	// 注意：此字段可能返回 null，表示取不到有效值。
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 规则一致性状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Consistency *string `json:"Consistency,omitnil,omitempty" name:"Consistency"`

	// 泳道规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rules []*GovernanceLaneRule `json:"Rules,omitnil,omitempty" name:"Rules"`
}

// Predefined struct for user
type DeleteGovernanceLaneGroupsRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*DeleteGovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

type DeleteGovernanceLaneGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*DeleteGovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

func (r *DeleteGovernanceLaneGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceLaneGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LaneGroups")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceLaneGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceLaneGroupsResponseParams struct {
	// 是否创建成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceLaneGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceLaneGroupsResponseParams `json:"Response"`
}

func (r *DeleteGovernanceLaneGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceLaneGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceNamespacesRequestParams struct {
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

type DeleteGovernanceNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

func (r *DeleteGovernanceNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceNamespaces")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceNamespacesResponseParams struct {
	// 删除是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceNamespacesResponseParams `json:"Response"`
}

func (r *DeleteGovernanceNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceServicesRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

type DeleteGovernanceServicesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

func (r *DeleteGovernanceServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceServices")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteGovernanceServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteGovernanceServicesResponseParams struct {
	// 删除服务结果。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteGovernanceServicesResponse struct {
	*tchttp.BaseResponse
	Response *DeleteGovernanceServicesResponseParams `json:"Response"`
}

func (r *DeleteGovernanceServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteGovernanceServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNativeGatewayServerGroupRequestParams struct {
	// 网关实例id。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DeleteNativeGatewayServerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DeleteNativeGatewayServerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNativeGatewayServerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteNativeGatewayServerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNativeGatewayServerGroupResponseParams struct {
	// 删除信息
	Result *DeleteNativeGatewayServerGroupResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteNativeGatewayServerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteNativeGatewayServerGroupResponseParams `json:"Response"`
}

func (r *DeleteNativeGatewayServerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNativeGatewayServerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DeleteNativeGatewayServerGroupResult struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 删除状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type DeleteNativeGatewayServiceSourceRequestParams struct {
	// 网关实例 ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源实例 ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`
}

type DeleteNativeGatewayServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例 ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源实例 ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`
}

func (r *DeleteNativeGatewayServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNativeGatewayServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayID")
	delete(f, "SourceID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteNativeGatewayServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteNativeGatewayServiceSourceResponseParams struct {
	// 结果
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteNativeGatewayServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteNativeGatewayServiceSourceResponseParams `json:"Response"`
}

func (r *DeleteNativeGatewayServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteNativeGatewayServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWafDomainsRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// WAF 防护域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

type DeleteWafDomainsRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// WAF 防护域名列表
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

func (r *DeleteWafDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWafDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Domains")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteWafDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteWafDomainsResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteWafDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DeleteWafDomainsResponseParams `json:"Response"`
}

func (r *DeleteWafDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteWafDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailBindableResourcesRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型：model_api、mcp_server 或 agent_api</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>当前策略 ID；用于排除自身占用</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>按资源名称或路径模糊搜索</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页数量，范围 1～100，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAIGWCustomGuardrailBindableResourcesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型：model_api、mcp_server 或 agent_api</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>当前策略 ID；用于排除自身占用</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>按资源名称或路径模糊搜索</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页数量，范围 1～100，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAIGWCustomGuardrailBindableResourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailBindableResourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "PolicyId")
	delete(f, "Keyword")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailBindableResourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailBindableResourcesResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DescribeAIGWCustomGuardrailBindableResourcesResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailBindableResourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailBindableResourcesResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailBindableResourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailBindableResourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailBindableResourcesResult struct {
	// <p>符合条件的资源总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>可绑定资源列表</p>
	DataList []*CustomGuardrailBindableResource `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailCapabilitiesRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeAIGWCustomGuardrailCapabilitiesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeAIGWCustomGuardrailCapabilitiesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailCapabilitiesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailCapabilitiesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailCapabilitiesResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DescribeAIGWCustomGuardrailCapabilitiesResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailCapabilitiesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailCapabilitiesResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailCapabilitiesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailCapabilitiesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailCapabilitiesResult struct {
	// <p>支持该能力的最低网关版本，当前为 3.9.6</p>
	MinGatewayVersion *string `json:"MinGatewayVersion,omitnil,omitempty" name:"MinGatewayVersion"`

	// <p>支持绑定的业务资源类型</p>
	SupportedResourceTypes []*string `json:"SupportedResourceTypes,omitnil,omitempty" name:"SupportedResourceTypes"`

	// <p>当前控制面允许绑定的协议分类，以返回值为准；不表示每种协议变体均可用。目前不开放 Dify、Custom Agent、Legacy SSE MCP。</p>
	SupportedProtocols []*string `json:"SupportedProtocols,omitnil,omitempty" name:"SupportedProtocols"`

	// <p>当前允许配置的审核方向，仅 input（仅输入）和 both（输入加输出）。</p>
	SupportedDirections []*string `json:"SupportedDirections,omitnil,omitempty" name:"SupportedDirections"`

	// <p>是否支持流式请求与响应审核</p>
	SupportsStreaming *bool `json:"SupportsStreaming,omitnil,omitempty" name:"SupportsStreaming"`

	// <p>是否支持自定义审核响应字段映射</p>
	SupportsFieldMapping *bool `json:"SupportsFieldMapping,omitnil,omitempty" name:"SupportsFieldMapping"`

	// <p>系统默认拦截提示</p>
	DefaultBlockMessage *string `json:"DefaultBlockMessage,omitnil,omitempty" name:"DefaultBlockMessage"`

	// <p>拦截提示最大字符数</p>
	MaxBlockMessageLength *int64 `json:"MaxBlockMessageLength,omitnil,omitempty" name:"MaxBlockMessageLength"`

	// <p>控制面公布的能力限制/默认值，不是当前请求可修改的配置对象，也不是逐个 DP 实时读取值。窗口大小、并发审核数等未作为策略 API 入参开放。</p>
	Limits *CustomGuardrailCapabilityLimits `json:"Limits,omitnil,omitempty" name:"Limits"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailHitsRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询起始时间，Unix 秒级时间戳</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，Unix 秒级时间戳</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页数量，范围 1～100，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>审核记录过滤条件</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAIGWCustomGuardrailHitsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询起始时间，Unix 秒级时间戳</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间，Unix 秒级时间戳</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>单页数量，范围 1～100，默认 20</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>审核记录过滤条件</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAIGWCustomGuardrailHitsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailHitsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailHitsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailHitsResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DescribeAIGWCustomGuardrailHitsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailHitsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailHitsResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailHitsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailHitsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailHitsResult struct {
	// <p>时间范围和过滤条件内匹配的审核日志总数，分页前统计；不再限定为最多 1000 条。日志异常条目可能无法解析为 Hits。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>当前页审核记录，按时间倒序；同一业务请求的多次送审会产生多条记录，不能直接把条数当业务请求数。</p>
	Hits []*CustomGuardrailHit `json:"Hits,omitnil,omitempty" name:"Hits"`

	// <p>兼容字段，当前分页查询返回 false；用 Offset、Limit、TotalCount 翻页。1000 条限制只适用于导出接口。</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyListRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>单页数量，范围 1～100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>按策略名称或描述模糊搜索</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>策略过滤条件</p>
	Filters []*CustomGuardrailPolicyFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWCustomGuardrailPolicyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>单页数量，范围 1～100</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>按策略名称或描述模糊搜索</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>策略过滤条件</p>
	Filters []*CustomGuardrailPolicyFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页偏移量，最小 0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWCustomGuardrailPolicyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Keyword")
	delete(f, "Filters")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailPolicyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyListResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DescribeAIGWCustomGuardrailPolicyListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailPolicyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailPolicyListResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailPolicyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailPolicyListResult struct {
	// <p>符合条件的策略总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>策略列表</p>
	DataList []*CustomGuardrailPolicy `json:"DataList,omitnil,omitempty" name:"DataList"`
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

type DescribeAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`
}

func (r *DescribeAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *DescribeAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *DescribeAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeAIGWCustomGuardrailPolicyResult struct {
	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>策略名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>策略描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>策略期望启用状态；实际生效还需检查 EffectiveEnabled 和 SyncStatus。</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>当前控制面计算值：Enabled=true 且 SyncStatus=synced 时为 true。不代表一次真实业务请求已通过审核，也不替代 DP 同步/链路验证。</p>
	EffectiveEnabled *bool `json:"EffectiveEnabled,omitnil,omitempty" name:"EffectiveEnabled"`

	// <p>审核服务配置</p>
	ServiceConfig *CustomGuardrailServiceConfig `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核引擎鉴权的脱敏视图，仅返回鉴权类型、Header 名和密钥存在状态，不返回 ApiKey。</p>
	AuthConfig *CustomGuardrailAuthConfig `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>审核响应判定配置</p>
	DecisionConfig *CustomGuardrailDecisionConfig `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>处理行为配置</p>
	BehaviorConfig *CustomGuardrailBehaviorConfig `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>过滤与采样配置</p>
	FilterConfig *CustomGuardrailFilterConfig `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>生效范围</p>
	Scope *CustomGuardrailScope `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>业务资源到 Kong Route 的绑定及插件投影信息，一个业务资源可能对应多个 Route。</p>
	Bindings []*CustomGuardrailPolicyBinding `json:"Bindings,omitnil,omitempty" name:"Bindings"`

	// <p>同步状态：pending 待同步，synced 已完成本次配置同步，partial 部分失败，failed 失败。需结合 FailedResources/SyncError；synced 不等于已完成所有数据面实例的业务端到端验证。</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>配置同步错误摘要，无错误时可能省略。</p>
	SyncError *string `json:"SyncError,omitnil,omitempty" name:"SyncError"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>最后修改时间</p>
	ModificationTime *string `json:"ModificationTime,omitnil,omitempty" name:"ModificationTime"`
}

// Predefined struct for user
type DescribeAllConfigFileTemplatesRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeAllConfigFileTemplatesRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeAllConfigFileTemplatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllConfigFileTemplatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAllConfigFileTemplatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAllConfigFileTemplatesResponseParams struct {
	// 数据总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 配置文件模板列表
	ConfigFileTemplates []*ConfigFileTemplate `json:"ConfigFileTemplates,omitnil,omitempty" name:"ConfigFileTemplates"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAllConfigFileTemplatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAllConfigFileTemplatesResponseParams `json:"Response"`
}

func (r *DescribeAllConfigFileTemplatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAllConfigFileTemplatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScalerResourceStrategiesRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`
}

type DescribeAutoScalerResourceStrategiesRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`
}

func (r *DescribeAutoScalerResourceStrategiesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScalerResourceStrategiesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoScalerResourceStrategiesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScalerResourceStrategiesResponseParams struct {
	// 获取云原生API网关实例弹性伸缩策略列表响应结果。
	Result *ListCloudNativeAPIGatewayStrategyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoScalerResourceStrategiesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoScalerResourceStrategiesResponseParams `json:"Response"`
}

func (r *DescribeAutoScalerResourceStrategiesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScalerResourceStrategiesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScalerResourceStrategyBindingGroupsRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 查询偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数量限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeAutoScalerResourceStrategyBindingGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 查询偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询数量限制
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeAutoScalerResourceStrategyBindingGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScalerResourceStrategyBindingGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAutoScalerResourceStrategyBindingGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAutoScalerResourceStrategyBindingGroupsResponseParams struct {
	// 云原生API网关实例策略绑定网关分组列表响应结果
	Result *ListCloudNativeAPIGatewayStrategyBindingGroupInfoResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAutoScalerResourceStrategyBindingGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAutoScalerResourceStrategyBindingGroupsResponseParams `json:"Response"`
}

func (r *DescribeAutoScalerResourceStrategyBindingGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAutoScalerResourceStrategyBindingGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNGWServicesWithRoutesRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表 offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name,upstreamType</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCNGWServicesWithRoutesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表 offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name,upstreamType</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCNGWServicesWithRoutesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNGWServicesWithRoutesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCNGWServicesWithRoutesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCNGWServicesWithRoutesResponseParams struct {
	// <p>无</p>
	Result *KongServiceWithRoutes `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCNGWServicesWithRoutesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCNGWServicesWithRoutesResponseParams `json:"Response"`
}

func (r *DescribeCNGWServicesWithRoutesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCNGWServicesWithRoutesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCORSRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

type DescribeCloudNativeAPIGatewayCORSRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 跨域插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

func (r *DescribeCloudNativeAPIGatewayCORSRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCORSRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayCORSRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCORSResponseParams struct {
	// 出参
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *DescribeKongCORSResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayCORSResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayCORSResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayCORSResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCORSResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCanaryRulesRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务 ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>灰度规则类别 Standard｜Lane</p>
	RuleType *string `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>排序参数</p><p>枚举值：</p><ul><li>Priority： 优先级</li></ul>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 Header,Query,Body,Cookie,System,Method,Path,ServiceID,ServiceName</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayCanaryRulesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务 ID</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>灰度规则类别 Standard｜Lane</p>
	RuleType *string `json:"RuleType,omitnil,omitempty" name:"RuleType"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>排序参数</p><p>枚举值：</p><ul><li>Priority： 优先级</li></ul>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 Header,Query,Body,Cookie,System,Method,Path,ServiceID,ServiceName</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayCanaryRulesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCanaryRulesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceId")
	delete(f, "RuleType")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "OrderField")
	delete(f, "OrderType")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayCanaryRulesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCanaryRulesResponseParams struct {
	// <p>灰度规则列表</p>
	Result *CloudAPIGatewayCanaryRuleList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayCanaryRulesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayCanaryRulesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayCanaryRulesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCanaryRulesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCertificateDetailsRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeCloudNativeAPIGatewayCertificateDetailsRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeCloudNativeAPIGatewayCertificateDetailsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCertificateDetailsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayCertificateDetailsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams struct {
	// 无
	Result *KongCertificate `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayCertificateDetailsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayCertificateDetailsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayCertificateDetailsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCertificateDetailsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCertificatesRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持BindDomain ，Name</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`
}

type DescribeCloudNativeAPIGatewayCertificatesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持BindDomain ，Name</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`
}

func (r *DescribeCloudNativeAPIGatewayCertificatesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCertificatesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "CertType")
	delete(f, "CertUsage")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayCertificatesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayCertificatesResponseParams struct {
	// <p>无</p>
	Result *KongCertificatesList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayCertificatesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayCertificatesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayCertificatesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayCertificatesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConfigRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id，不填时为默认分组
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DescribeCloudNativeAPIGatewayConfigRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id，不填时为默认分组
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DescribeCloudNativeAPIGatewayConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConfigResponseParams struct {
	// 获取云原生API网关响应结果。
	Result *DescribeCloudNativeAPIGatewayConfigResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConfigResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCloudNativeAPIGatewayConfigResult struct {
	// 网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组网络配置列表。
	ConfigList []*CloudNativeAPIGatewayConfig `json:"ConfigList,omitnil,omitempty" name:"ConfigList"`

	// 分组子网信息
	GroupSubnetId *string `json:"GroupSubnetId,omitnil,omitempty" name:"GroupSubnetId"`

	// 分组VPC信息
	GroupVpcId *string `json:"GroupVpcId,omitnil,omitempty" name:"GroupVpcId"`

	// 分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupListRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>必填，每页条数范围 [1, 100]，作用于整个合并列表。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>整个合并列表的起始位置，从 0 开始。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>必填，每页条数范围 [1, 100]，作用于整个合并列表。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>整个合并列表的起始位置，从 0 开始。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerGroupListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupListResponseParams struct {
	// <p>普通查询返回合并列表及总数，保持原字段结构。存量组保留 cg-*，部门用 UUID；部门 Status 映射为 Enable/Disable（soft_deleted 原样），BindCount 为直属成员数，缺失时间返回空字符串。SourceType 保持公共资源来源语义，实例内部门为 Private，SyncedVersion 为空。授权资源查询仍为原组列表。</p>
	Result *CNAPIGwConsumerGroupList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerGroupListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组ID</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组ID</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// <p>消费者组详情。</p>
	Result *CNAPIGwConsumerGroup `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerListRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>页显示条数，最大20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者来源筛选：manual / sync（小写），与现有控制面校验一致。</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>目录消费者状态筛选：active / disabled / soft_deleted（小写）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>仅查询指定同步源产生的消费者。</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>仅查询不属于外部同步源的消费者；不能与 SyncSourceId 同时设置。</p>
	WithoutSyncSource *bool `json:"WithoutSyncSource,omitnil,omitempty" name:"WithoutSyncSource"`
}

type DescribeCloudNativeAPIGatewayConsumerListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>页显示条数，最大20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者来源筛选：manual / sync（小写），与现有控制面校验一致。</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>目录消费者状态筛选：active / disabled / soft_deleted（小写）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>仅查询指定同步源产生的消费者。</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>仅查询不属于外部同步源的消费者；不能与 SyncSourceId 同时设置。</p>
	WithoutSyncSource *bool `json:"WithoutSyncSource,omitnil,omitempty" name:"WithoutSyncSource"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "Origin")
	delete(f, "Status")
	delete(f, "SyncSourceId")
	delete(f, "WithoutSyncSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerListResponseParams struct {
	// <p>消费者列表</p>
	Result *CNAPIGwConsumerList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`
}

type DescribeCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayConsumerResponseParams struct {
	// <p>消费者详情</p>
	Result *CNAPIGwConsumer `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

type DescribeCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`
}

func (r *DescribeCloudNativeAPIGatewayIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayIPRestrictionResponseParams struct {
	// 出参
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *DescribeKongIpRestrictionResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayIPRestrictionResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayInfoByIpRequestParams struct {
	// 云原生网关的公网ip
	PublicNetworkIP *string `json:"PublicNetworkIP,omitnil,omitempty" name:"PublicNetworkIP"`
}

type DescribeCloudNativeAPIGatewayInfoByIpRequest struct {
	*tchttp.BaseRequest
	
	// 云原生网关的公网ip
	PublicNetworkIP *string `json:"PublicNetworkIP,omitnil,omitempty" name:"PublicNetworkIP"`
}

func (r *DescribeCloudNativeAPIGatewayInfoByIpRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayInfoByIpRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "PublicNetworkIP")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayInfoByIpRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayInfoByIpResponseParams struct {
	// 出参
	Result *DescribeInstanceInfoByIpResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayInfoByIpResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayInfoByIpResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayInfoByIpResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayInfoByIpResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识。</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识。</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>模型 API 信息。</p>
	Result *CloudNativeAPIGatewayLLMModelAPI `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIsRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数，范围 [1, 1000]，默认 10。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置，从 0 开始。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件。当前未启用具体字段。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模糊匹配模型 API 名称。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>消费者组 ID（以 cg- 开头），与 UseToBind 搭配使用。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>是否用于绑定场景。true 时仅返回可被绑定到指定消费者组的模型 API。</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>消费者 ID（以 consumer- 开头）。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>密钥ID</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数，范围 [1, 1000]，默认 10。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置，从 0 开始。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件。当前未启用具体字段。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模糊匹配模型 API 名称。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>消费者组 ID（以 cg- 开头），与 UseToBind 搭配使用。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>是否用于绑定场景。true 时仅返回可被绑定到指定消费者组的模型 API。</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>消费者 ID（以 consumer- 开头）。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>密钥ID</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "ConsumerGroupId")
	delete(f, "UseToBind")
	delete(f, "ConsumerId")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelAPIsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelAPIsResponseParams struct {
	// <p>模型 API 列表。</p>
	Result *ListCloudNativeAPIGatewayLLMModelAPI `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelAPIsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelAPIsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelAPIsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型服务 ID，全局唯一标识。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型服务 ID，全局唯一标识。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>模型服务。</p>
	Result *CloudNativeAPIGatewayLLMModelService `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServicesRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>返回数量，默认为 10，最大值为 1000。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是“与”的关系，支持 Name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>通过模型 API 筛选模型服务</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>通过密匙查询绑定的模型服务</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>搜索关键词，模糊匹配 name 和 description</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeCloudNativeAPIGatewayLLMModelServicesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>返回数量，默认为 10，最大值为 1000。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是“与”的关系，支持 Name</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>通过模型 API 筛选模型服务</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>通过密匙查询绑定的模型服务</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>搜索关键词，模糊匹配 name 和 description</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "ModelAPIId")
	delete(f, "SecretKeyId")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelServicesResponseParams struct {
	// <p>模型服务列表。</p>
	Result *ListCloudNativeAPIGatewayLLMModelService `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelServicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelServicesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayNodesRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 实例分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 翻页获取多少个
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页从第几个开始获取
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayNodesRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 实例分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 翻页获取多少个
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页从第几个开始获取
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayNodesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayNodesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayNodesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayNodesResponseParams struct {
	// 获取云原生网关节点列表结果。
	Result *DescribeCloudNativeAPIGatewayNodesResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayNodesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayNodesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayNodesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayNodesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCloudNativeAPIGatewayNodesResult struct {
	// 获取云原生API网关节点列表响应结果。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 云原生API网关节点列表。
	NodeList []*CloudNativeAPIGatewayNode `json:"NodeList,omitnil,omitempty" name:"NodeList"`
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayPortsRequestParams struct {
	// 云原生API网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeCloudNativeAPIGatewayPortsRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeCloudNativeAPIGatewayPortsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayPortsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayPortsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayPortsResponseParams struct {
	// 云原生API网关实例协议端口列表响应结果
	Result *DescribeGatewayInstancePortResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayPortsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayPortsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayPortsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayPortsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayRequestParams struct {
	// 云原生API网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeCloudNativeAPIGatewayRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeCloudNativeAPIGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayResponseParams struct {
	// 获取云原生API网关基础信息响应结果。
	Result *DescribeCloudNativeAPIGatewayResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeCloudNativeAPIGatewayResult struct {
	// <p>云原生API网关ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>云原生API网关状态。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>云原生API网关名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>云原生API网关类型。</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>实例版本：</p><ul><li>2.4.1</li><li>2.5.1</li></ul>
	GatewayVersion *string `json:"GatewayVersion,omitnil,omitempty" name:"GatewayVersion"`

	// <p>云原生API网关节点信息。</p>
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// <p>云原生API网关vpc配置。</p>
	VpcConfig *CloudNativeAPIGatewayVpcConfig `json:"VpcConfig,omitnil,omitempty" name:"VpcConfig"`

	// <p>云原生API网关描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>云原生API网关创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>实例的标签信息</p>
	Tags []*InstanceTagInfo `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>是否开启 cls 日志</p>
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// <p>付费模式，0表示后付费，1预付费</p>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>实例版本，当前支持开发版、标准版、专业版【TRIAL、STANDARD、PROFESSIONAL】</p>
	FeatureVersion *string `json:"FeatureVersion,omitnil,omitempty" name:"FeatureVersion"`

	// <p>公网出流量带宽，[1,2048]Mbps</p>
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// <p>自动续费标记，0表示默认状态(用户未设置，即初始状态)；<br>1表示自动续费，2表示明确不自动续费(用户设置)，若业务无续费概念或无需自动续费，需要设置为0</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>到期时间，预付费时使用</p>
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// <p>隔离时间，实例隔离时使用</p>
	IsolateTime *string `json:"IsolateTime,omitnil,omitempty" name:"IsolateTime"`

	// <p>是否开启客户端公网。</p>
	EnableInternet *bool `json:"EnableInternet,omitnil,omitempty" name:"EnableInternet"`

	// <p>实例实际的地域信息</p>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>Ingress class名称</p>
	IngressClassName *string `json:"IngressClassName,omitnil,omitempty" name:"IngressClassName"`

	// <p>公网计费方式。可选取值 BANDWIDTH | TRAFFIC ，表示按带宽和按流量计费。</p>
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// <p>云原生API网关小版本号</p>
	GatewayMinorVersion *string `json:"GatewayMinorVersion,omitnil,omitempty" name:"GatewayMinorVersion"`

	// <p>实例监听的端口信息</p>
	InstancePort *InstancePort `json:"InstancePort,omitnil,omitempty" name:"InstancePort"`

	// <p>公网CLB默认类型</p>
	LoadBalancerType *string `json:"LoadBalancerType,omitnil,omitempty" name:"LoadBalancerType"`

	// <p>公网IP地址列表</p>
	PublicIpAddresses []*string `json:"PublicIpAddresses,omitnil,omitempty" name:"PublicIpAddresses"`

	// <p>是否开启删除保护</p>
	DeleteProtect *bool `json:"DeleteProtect,omitnil,omitempty" name:"DeleteProtect"`

	// <p>表示可以升级的版本号</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	AvailableVersions []*string `json:"AvailableVersions,omitnil,omitempty" name:"AvailableVersions"`

	// <p>网关可以升级的版本号列表</p>
	AvailableUpgradeVersions []*string `json:"AvailableUpgradeVersions,omitnil,omitempty" name:"AvailableUpgradeVersions"`

	// <p>是否提示可升级</p>
	AvailableUpgrade *bool `json:"AvailableUpgrade,omitnil,omitempty" name:"AvailableUpgrade"`

	// <p>可回退的版本</p>
	AvailableRollbackVersion *string `json:"AvailableRollbackVersion,omitnil,omitempty" name:"AvailableRollbackVersion"`

	// <p>强制跳转HTTPS开关</p>
	ForceHTTPSRedirect *bool `json:"ForceHTTPSRedirect,omitnil,omitempty" name:"ForceHTTPSRedirect"`

	// <p>内网IP地址列表</p>
	PrivateIpAddresses []*string `json:"PrivateIpAddresses,omitnil,omitempty" name:"PrivateIpAddresses"`
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayRouteRateLimitRequestParams struct {
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由Id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeCloudNativeAPIGatewayRouteRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由Id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeCloudNativeAPIGatewayRouteRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayRouteRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayRouteRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayRouteRateLimitResponseParams struct {
	// 获取云原生网关限流插件(路由)
	Result *CloudNativeAPIGatewayRateLimitDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayRouteRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayRouteRateLimitResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayRouteRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayRouteRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayRoutesRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>翻页单页查询限制数量[0,1000], 默认值0</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页单页偏移量，默认值0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>按服务 ID 查询路由。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>服务的名字，精确匹配</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>路由的名字，精确匹配</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name, path, host, method, service, protocol</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>路由类型</p>
	RouteTypes []*string `json:"RouteTypes,omitnil,omitempty" name:"RouteTypes"`

	// <p>是否将灰度规则可能带来的路由排在原始路由前</p>
	GrayRoutesFirst *bool `json:"GrayRoutesFirst,omitnil,omitempty" name:"GrayRoutesFirst"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>按标签 ID 过滤路由（AND 语义，需同时命中所有传入的 tag），最多 10 个。关联需求：路由/服务标签分组管理</p>
	TagIds []*int64 `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>按标签 K:V 过滤路由（AND 语义，前端下拉直传场景），最多 10 个。与 TagIds 同时传时取交集</p>
	TagFilters []*TagKVFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>按路由名称或路由 ID 模糊查询。</p>
	RouteNameOrID *string `json:"RouteNameOrID,omitnil,omitempty" name:"RouteNameOrID"`
}

type DescribeCloudNativeAPIGatewayRoutesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>翻页单页查询限制数量[0,1000], 默认值0</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>翻页单页偏移量，默认值0</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>按服务 ID 查询路由。</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>服务的名字，精确匹配</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>路由的名字，精确匹配</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name, path, host, method, service, protocol</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>路由类型</p>
	RouteTypes []*string `json:"RouteTypes,omitnil,omitempty" name:"RouteTypes"`

	// <p>是否将灰度规则可能带来的路由排在原始路由前</p>
	GrayRoutesFirst *bool `json:"GrayRoutesFirst,omitnil,omitempty" name:"GrayRoutesFirst"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`

	// <p>按标签 ID 过滤路由（AND 语义，需同时命中所有传入的 tag），最多 10 个。关联需求：路由/服务标签分组管理</p>
	TagIds []*int64 `json:"TagIds,omitnil,omitempty" name:"TagIds"`

	// <p>按标签 K:V 过滤路由（AND 语义，前端下拉直传场景），最多 10 个。与 TagIds 同时传时取交集</p>
	TagFilters []*TagKVFilter `json:"TagFilters,omitnil,omitempty" name:"TagFilters"`

	// <p>按路由名称或路由 ID 模糊查询。</p>
	RouteNameOrID *string `json:"RouteNameOrID,omitnil,omitempty" name:"RouteNameOrID"`
}

func (r *DescribeCloudNativeAPIGatewayRoutesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayRoutesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "ServiceId")
	delete(f, "ServiceName")
	delete(f, "RouteName")
	delete(f, "Filters")
	delete(f, "RouteTypes")
	delete(f, "GrayRoutesFirst")
	delete(f, "OrderField")
	delete(f, "OrderType")
	delete(f, "TagIds")
	delete(f, "TagFilters")
	delete(f, "RouteNameOrID")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayRoutesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayRoutesResponseParams struct {
	// <p>云原生网关路由列表。</p>
	Result *KongServiceRouteList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayRoutesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayRoutesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayRoutesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayRoutesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyListRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数，范围 [1, 100]，默认 10。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置，从 0 开始。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件。支持 Status、GenerateType、SecretType、CredentialGenerateType、CreationSource，以及 ExpirationStatus。ExpirationStatus 取 Permanent、Valid、ExpiringSoon、Expired；Values 不能为空，不接受 NotApplicable，仅支持 ResourceType=Consumer 或省略。不同字段 AND，同字段多值 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模糊匹配密钥名称。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>对应资源的 ID（消费者 ID 或模型服务 ID）。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>密钥归属资源类型。UseToBind=true 时必填。</p><p>枚举值：</p><ul><li>Consumer：消费者</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>是否用于绑定场景。true 时返回可被绑定到指定资源的密钥。</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>可选 Boolean，默认 false。仅传 true 且返回记录 ResourceType=Consumer 时，额外返回 CredentialGenerateType、CreationSource、BatchId；省略或 false 时不返回这三个字段，原字段和返回结构保持不变。此参数只控制展示字段，不控制 Filters 是否生效。</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

type DescribeCloudNativeAPIGatewaySecretKeyListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数，范围 [1, 100]，默认 10。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置，从 0 开始。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件。支持 Status、GenerateType、SecretType、CredentialGenerateType、CreationSource，以及 ExpirationStatus。ExpirationStatus 取 Permanent、Valid、ExpiringSoon、Expired；Values 不能为空，不接受 NotApplicable，仅支持 ResourceType=Consumer 或省略。不同字段 AND，同字段多值 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模糊匹配密钥名称。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>对应资源的 ID（消费者 ID 或模型服务 ID）。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>密钥归属资源类型。UseToBind=true 时必填。</p><p>枚举值：</p><ul><li>Consumer：消费者</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>是否用于绑定场景。true 时返回可被绑定到指定资源的密钥。</p>
	UseToBind *bool `json:"UseToBind,omitnil,omitempty" name:"UseToBind"`

	// <p>可选 Boolean，默认 false。仅传 true 且返回记录 ResourceType=Consumer 时，额外返回 CredentialGenerateType、CreationSource、BatchId；省略或 false 时不返回这三个字段，原字段和返回结构保持不变。此参数只控制展示字段，不控制 Filters 是否生效。</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	delete(f, "UseToBind")
	delete(f, "IncludeCreationInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyListResponseParams struct {
	// <p>密钥列表</p>
	Result *CNAPIGwSecretKeyList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥id</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>可选 Boolean，默认 false。仅传 true 且返回记录 ResourceType=Consumer 时，额外返回 CredentialGenerateType、CreationSource、BatchId；省略或 false 时不返回这三个字段，原字段和返回结构保持不变。此参数只控制展示字段，不控制 Filters 是否生效。</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

type DescribeCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥id</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>可选 Boolean，默认 false。仅传 true 且返回记录 ResourceType=Consumer 时，额外返回 CredentialGenerateType、CreationSource、BatchId；省略或 false 时不返回这三个字段，原字段和返回结构保持不变。此参数只控制展示字段，不控制 Filters 是否生效。</p>
	IncludeCreationInfo *bool `json:"IncludeCreationInfo,omitnil,omitempty" name:"IncludeCreationInfo"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	delete(f, "IncludeCreationInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// <p>密钥详情。</p>
	Result *CNAPIGwSecretKey `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyValueRequestParams struct {
	// 实例 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// 指定从 AKSK 或 CAM 成对凭证中返回哪一半。取值：AccessKey（AKSK 返回 AccessKeyId，CAM 返回 SecretId）、SecretKey（AKSK 返回 SecretAccessKey，CAM 返回 SecretKey）。不传则保持原行为，仅返回 AccessKeyId 或 SecretId。
	SecretValueType *string `json:"SecretValueType,omitnil,omitempty" name:"SecretValueType"`
}

type DescribeCloudNativeAPIGatewaySecretKeyValueRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// 指定从 AKSK 或 CAM 成对凭证中返回哪一半。取值：AccessKey（AKSK 返回 AccessKeyId，CAM 返回 SecretId）、SecretKey（AKSK 返回 SecretAccessKey，CAM 返回 SecretKey）。不传则保持原行为，仅返回 AccessKeyId 或 SecretId。
	SecretValueType *string `json:"SecretValueType,omitnil,omitempty" name:"SecretValueType"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyValueRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	delete(f, "SecretValueType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaySecretKeyValueRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaySecretKeyValueResponseParams struct {
	// 密钥值
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaySecretKeyValueResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaySecretKeyValueResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaySecretKeyValueResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaySecretKeyValueResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServiceRateLimitRequestParams struct {
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DescribeCloudNativeAPIGatewayServiceRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关Id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DescribeCloudNativeAPIGatewayServiceRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServiceRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayServiceRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServiceRateLimitResponseParams struct {
	// 获取云原生网关限流插件(服务)
	Result *CloudNativeAPIGatewayRateLimitDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayServiceRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayServiceRateLimitResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayServiceRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServiceRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServicesLightRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 列表数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 列表 offset
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤条件，多个过滤条件之间是与的关系，支持 id、name、upstreamType
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayServicesLightRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 列表数量
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 列表 offset
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 过滤条件，多个过滤条件之间是与的关系，支持 id、name、upstreamType
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayServicesLightRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServicesLightRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayServicesLightRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServicesLightResponseParams struct {
	// 无
	Result *GatewayServices `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayServicesLightResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayServicesLightResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayServicesLightResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServicesLightResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServicesRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表 offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name,upstreamType</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

type DescribeCloudNativeAPIGatewayServicesRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>列表数量</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>列表 offset</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件，多个过滤条件之间是与的关系，支持 name,upstreamType</p>
	Filters []*ListFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>排序字段</p>
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// <p>排序方式</p><p>枚举值：</p><ul><li>DESC： 降序</li><li>ASC： 升序</li></ul>
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

func (r *DescribeCloudNativeAPIGatewayServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "OrderField")
	delete(f, "OrderType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayServicesResponseParams struct {
	// <p>无</p>
	Result *KongServices `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayServicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayServicesResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayUpstreamRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`
}

type DescribeCloudNativeAPIGatewayUpstreamRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`
}

func (r *DescribeCloudNativeAPIGatewayUpstreamRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayUpstreamRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayUpstreamRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayUpstreamResponseParams struct {
	// 无
	Result *KongUpstreamList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayUpstreamResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayUpstreamResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayUpstreamResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayUpstreamResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaysRequestParams struct {
	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>请求过滤参数，支持按照实例名称、ID和标签键值（Name、GatewayId、Tag）筛选</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>是否按照地域进行过滤</p>
	EnableRegionFilter *bool `json:"EnableRegionFilter,omitnil,omitempty" name:"EnableRegionFilter"`
}

type DescribeCloudNativeAPIGatewaysRequest struct {
	*tchttp.BaseRequest
	
	// <p>返回数量，默认为 20，最大值为 100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>请求过滤参数，支持按照实例名称、ID和标签键值（Name、GatewayId、Tag）筛选</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>是否按照地域进行过滤</p>
	EnableRegionFilter *bool `json:"EnableRegionFilter,omitnil,omitempty" name:"EnableRegionFilter"`
}

func (r *DescribeCloudNativeAPIGatewaysRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaysRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	delete(f, "EnableRegionFilter")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewaysRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewaysResponseParams struct {
	// <p>获取云原生API网关实例列表响应结果。</p>
	Result *ListCloudNativeAPIGatewayResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewaysResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewaysResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewaysResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewaysResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileGroupsRequestParams struct {
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 根据命名空间过滤
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 根据配置文件组名过滤
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 根据配置文件组名过滤
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 返回数量，默认为20，最大值为100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeConfigFileGroupsRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 根据命名空间过滤
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 根据配置文件组名过滤
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 根据配置文件组名过滤
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 返回数量，默认为20，最大值为100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeConfigFileGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "FileName")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileGroupsResponseParams struct {
	// 列表总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 配置文件组列表
	ConfigFileGroups []*ConfigFileGroup `json:"ConfigFileGroups,omitnil,omitempty" name:"ConfigFileGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileGroupsResponseParams `json:"Response"`
}

func (r *DescribeConfigFileGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseHistoriesRequestParams struct {
	// <p>TSE实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>组</p>
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>发布历史记录id，用于分页优化，一般指定 EndId，就不用指定 Offset，否则分页可能不连续</p>
	EndId *uint64 `json:"EndId,omitnil,omitempty" name:"EndId"`

	// <p>配置文件ID</p>
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeConfigFileReleaseHistoriesRequest struct {
	*tchttp.BaseRequest
	
	// <p>TSE实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>组</p>
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>发布历史记录id，用于分页优化，一般指定 EndId，就不用指定 Offset，否则分页可能不连续</p>
	EndId *uint64 `json:"EndId,omitnil,omitempty" name:"EndId"`

	// <p>配置文件ID</p>
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeConfigFileReleaseHistoriesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseHistoriesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "Name")
	delete(f, "EndId")
	delete(f, "ConfigFileId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileReleaseHistoriesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseHistoriesResponseParams struct {
	// <p>数据总数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>配置文件发布历史列表</p>
	ConfigFileReleaseHistories []*ConfigFileReleaseHistory `json:"ConfigFileReleaseHistories,omitnil,omitempty" name:"ConfigFileReleaseHistories"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileReleaseHistoriesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileReleaseHistoriesResponseParams `json:"Response"`
}

func (r *DescribeConfigFileReleaseHistoriesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseHistoriesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间名称
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件发布名称
	ReleaseName *string `json:"ReleaseName,omitnil,omitempty" name:"ReleaseName"`

	// 配置文件发布Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeConfigFileReleaseRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间名称
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组名称
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件发布名称
	ReleaseName *string `json:"ReleaseName,omitnil,omitempty" name:"ReleaseName"`

	// 配置文件发布Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeConfigFileReleaseRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "Name")
	delete(f, "ReleaseName")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileReleaseRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseResponseParams struct {
	// 配置文件发布详情
	ConfigFileRelease *ConfigFileRelease `json:"ConfigFileRelease,omitnil,omitempty" name:"ConfigFileRelease"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileReleaseResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileReleaseResponseParams `json:"Response"`
}

func (r *DescribeConfigFileReleaseResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseVersionsRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 配置文件ID
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`
}

type DescribeConfigFileReleaseVersionsRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 配置文件ID
	ConfigFileId *string `json:"ConfigFileId,omitnil,omitempty" name:"ConfigFileId"`
}

func (r *DescribeConfigFileReleaseVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "FileName")
	delete(f, "ConfigFileId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileReleaseVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleaseVersionsResponseParams struct {
	// 版本信息
	ReleaseVersions []*ReleaseVersion `json:"ReleaseVersions,omitnil,omitempty" name:"ReleaseVersions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileReleaseVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileReleaseVersionsResponseParams `json:"Response"`
}

func (r *DescribeConfigFileReleaseVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleaseVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleasesRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 只保护处于使用状态
	OnlyUse *bool `json:"OnlyUse,omitnil,omitempty" name:"OnlyUse"`

	// 发布名称
	ReleaseName *string `json:"ReleaseName,omitnil,omitempty" name:"ReleaseName"`

	// 排序字段，mtime/version/name
	// ，默认version
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序，asc/desc，默认 desc
	OrderDesc *string `json:"OrderDesc,omitnil,omitempty" name:"OrderDesc"`

	// 配置发布ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeConfigFileReleasesRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 文件名称
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`

	// 只保护处于使用状态
	OnlyUse *bool `json:"OnlyUse,omitnil,omitempty" name:"OnlyUse"`

	// 发布名称
	ReleaseName *string `json:"ReleaseName,omitnil,omitempty" name:"ReleaseName"`

	// 排序字段，mtime/version/name
	// ，默认version
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序，asc/desc，默认 desc
	OrderDesc *string `json:"OrderDesc,omitnil,omitempty" name:"OrderDesc"`

	// 配置发布ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeConfigFileReleasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "FileName")
	delete(f, "OnlyUse")
	delete(f, "ReleaseName")
	delete(f, "OrderField")
	delete(f, "OrderDesc")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileReleasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileReleasesResponseParams struct {
	// 总条数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 发布列表
	Releases []*ConfigFileRelease `json:"Releases,omitnil,omitempty" name:"Releases"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileReleasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileReleasesResponseParams `json:"Response"`
}

func (r *DescribeConfigFileReleasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileReleasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeConfigFileRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 配置文件Id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeConfigFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "Name")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFileResponseParams struct {
	// 配置文件
	ConfigFile *ConfigFile `json:"ConfigFile,omitnil,omitempty" name:"ConfigFile"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFileResponseParams `json:"Response"`
}

func (r *DescribeConfigFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFileResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFilesByGroupRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间名
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组名
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 返回数量，默认为20，最大值为100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeConfigFilesByGroupRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间名
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 组名
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 返回数量，默认为20，最大值为100。	
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeConfigFilesByGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFilesByGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Group")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFilesByGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFilesByGroupResponseParams struct {
	// 记录总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 配置文件列表
	ConfigFiles []*ConfigFile `json:"ConfigFiles,omitnil,omitempty" name:"ConfigFiles"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFilesByGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFilesByGroupResponseParams `json:"Response"`
}

func (r *DescribeConfigFilesByGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFilesByGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFilesRequestParams struct {
	// 命名空间名称
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 组名
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 标签列表
	Tags []*ConfigFileTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 返回数量，默认为20，最大值为100。	
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 配置文件ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeConfigFilesRequest struct {
	*tchttp.BaseRequest
	
	// 命名空间名称
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 组名
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置文件名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 标签列表
	Tags []*ConfigFileTag `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 返回数量，默认为20，最大值为100。	
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 偏移量，默认为0。	
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 配置文件ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeConfigFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Namespace")
	delete(f, "InstanceId")
	delete(f, "Group")
	delete(f, "Name")
	delete(f, "Tags")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeConfigFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeConfigFilesResponseParams struct {
	// 分页总数量
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 配置文件列表
	ConfigFiles []*ConfigFile `json:"ConfigFiles,omitnil,omitempty" name:"ConfigFiles"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeConfigFilesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeConfigFilesResponseParams `json:"Response"`
}

func (r *DescribeConfigFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeConfigFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeGatewayInstancePortResult struct {
	// 云原生API网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关实例协议端口列表
	GatewayInstancePortList []*GatewayInstanceSchemeAndPorts `json:"GatewayInstancePortList,omitnil,omitempty" name:"GatewayInstancePortList"`
}

// Predefined struct for user
type DescribeGovernanceAliasesRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名所指向的服务名。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间名。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间。
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名描述。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGovernanceAliasesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名所指向的服务名。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间名。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名。
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间。
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名描述。
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGovernanceAliasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceAliasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Service")
	delete(f, "Namespace")
	delete(f, "Alias")
	delete(f, "AliasNamespace")
	delete(f, "Comment")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceAliasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceAliasesResponseParams struct {
	// 服务别名总数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 服务别名列表。
	Content []*GovernanceAlias `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceAliasesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceAliasesResponseParams `json:"Response"`
}

func (r *DescribeGovernanceAliasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceAliasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceInstancesRequestParams struct {
	// <p>实例所在的服务名。</p>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>实例所在命名空间名。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>根据实例ip过滤，多个ip使用英文逗号分隔。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>根据实例版本过滤。</p>
	InstanceVersion *string `json:"InstanceVersion,omitnil,omitempty" name:"InstanceVersion"`

	// <p>根据实例协议过滤。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>根据实例健康状态过滤。false：表示不健康，true：表示健康。</p>
	HealthStatus *bool `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>根据实例隔离状态过滤。false：表示非隔离，true：表示隔离中。</p>
	Isolate *bool `json:"Isolate,omitnil,omitempty" name:"Isolate"`

	// <p>根据元数据信息过滤。目前只支持一组元数据键值，若传了多个键值对，只会以第一个过滤。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>地域</p>
	Location *Location `json:"Location,omitnil,omitempty" name:"Location"`
}

type DescribeGovernanceInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例所在的服务名。</p>
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>实例所在命名空间名。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>根据实例ip过滤，多个ip使用英文逗号分隔。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>根据实例版本过滤。</p>
	InstanceVersion *string `json:"InstanceVersion,omitnil,omitempty" name:"InstanceVersion"`

	// <p>根据实例协议过滤。</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>根据实例健康状态过滤。false：表示不健康，true：表示健康。</p>
	HealthStatus *bool `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>根据实例隔离状态过滤。false：表示非隔离，true：表示隔离中。</p>
	Isolate *bool `json:"Isolate,omitnil,omitempty" name:"Isolate"`

	// <p>根据元数据信息过滤。目前只支持一组元数据键值，若传了多个键值对，只会以第一个过滤。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>地域</p>
	Location *Location `json:"Location,omitnil,omitempty" name:"Location"`
}

func (r *DescribeGovernanceInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Service")
	delete(f, "Namespace")
	delete(f, "InstanceId")
	delete(f, "Host")
	delete(f, "InstanceVersion")
	delete(f, "Protocol")
	delete(f, "HealthStatus")
	delete(f, "Isolate")
	delete(f, "Metadatas")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Location")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceInstancesResponseParams struct {
	// <p>服务实例总数量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>服务里实例列表。</p>
	Content []*GovernanceInstance `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>地域</p>
	Location *Location `json:"Location,omitnil,omitempty" name:"Location"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceInstancesResponseParams `json:"Response"`
}

func (r *DescribeGovernanceInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceLaneGroupsRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页查询偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 泳道名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 泳道ID
	GroupID *string `json:"GroupID,omitnil,omitempty" name:"GroupID"`

	// 是否展示泳道规则列表
	Brief *bool `json:"Brief,omitnil,omitempty" name:"Brief"`
}

type DescribeGovernanceLaneGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页查询偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 泳道名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 泳道ID
	GroupID *string `json:"GroupID,omitnil,omitempty" name:"GroupID"`

	// 是否展示泳道规则列表
	Brief *bool `json:"Brief,omitnil,omitempty" name:"Brief"`
}

func (r *DescribeGovernanceLaneGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceLaneGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Name")
	delete(f, "GroupID")
	delete(f, "Brief")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceLaneGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceLaneGroupsResponseParams struct {
	// 总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 泳道规则列表
	LaneGroups []*GovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceLaneGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceLaneGroupsResponseParams `json:"Response"`
}

func (r *DescribeGovernanceLaneGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceLaneGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceNamespacesRequestParams struct {
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 根据命名空间名称过滤。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 是否开启同步到全局注册中心	
	SyncToGlobalRegistry *string `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeGovernanceNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 根据命名空间名称过滤。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 是否开启同步到全局注册中心	
	SyncToGlobalRegistry *string `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// 偏移量，默认为0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为20，最大值为100。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeGovernanceNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Name")
	delete(f, "SyncToGlobalRegistry")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceNamespacesResponseParams struct {
	// 列表总数量。
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 治理中心命名空间实例列表。
	Content []*GovernanceNamespace `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceNamespacesResponseParams `json:"Response"`
}

func (r *DescribeGovernanceNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServiceContractVersionsRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`
}

type DescribeGovernanceServiceContractVersionsRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`
}

func (r *DescribeGovernanceServiceContractVersionsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServiceContractVersionsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Namespace")
	delete(f, "Service")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceServiceContractVersionsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServiceContractVersionsResponseParams struct {
	// 服务契约版本列表
	GovernanceServiceContractVersions []*GovernanceServiceContractVersion `json:"GovernanceServiceContractVersions,omitnil,omitempty" name:"GovernanceServiceContractVersions"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceServiceContractVersionsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceServiceContractVersionsResponseParams `json:"Response"`
}

func (r *DescribeGovernanceServiceContractVersionsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServiceContractVersionsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServiceContractsRequestParams struct {
	// 北极星引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 契约名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 契约版本
	ContractVersion *string `json:"ContractVersion,omitnil,omitempty" name:"ContractVersion"`

	// 契约协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 是否只展示基本信息
	Brief *bool `json:"Brief,omitnil,omitempty" name:"Brief"`
}

type DescribeGovernanceServiceContractsRequest struct {
	*tchttp.BaseRequest
	
	// 北极星引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 分页偏移量
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 分页条数
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 契约名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 契约版本
	ContractVersion *string `json:"ContractVersion,omitnil,omitempty" name:"ContractVersion"`

	// 契约协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 是否只展示基本信息
	Brief *bool `json:"Brief,omitnil,omitempty" name:"Brief"`
}

func (r *DescribeGovernanceServiceContractsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServiceContractsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Namespace")
	delete(f, "Service")
	delete(f, "Name")
	delete(f, "ContractVersion")
	delete(f, "Protocol")
	delete(f, "Brief")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceServiceContractsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServiceContractsResponseParams struct {
	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 返回条数
	Size *int64 `json:"Size,omitnil,omitempty" name:"Size"`

	// 契约定义列表
	ServiceContracts []*GovernanceServiceContract `json:"ServiceContracts,omitnil,omitempty" name:"ServiceContracts"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceServiceContractsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceServiceContractsResponseParams `json:"Response"`
}

func (r *DescribeGovernanceServiceContractsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServiceContractsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServicesRequestParams struct {
	// <p>按照服务名过滤，精确匹配。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>按照命名空间过滤，精确匹配。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>使用元数据过滤，目前只支持一组元组数，若传了多条，只会使用第一条元数据过滤。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>tse 实例 id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务所属部门。</p>
	Department *string `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>服务所属业务。</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>服务中实例的ip，用来过滤服务。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>是否只查询存在健康实例的服务</p>
	OnlyExistHealthyInstance *bool `json:"OnlyExistHealthyInstance,omitnil,omitempty" name:"OnlyExistHealthyInstance"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *string `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// <p>过滤筛选条件</p>
	StatusFilter []*Filter `json:"StatusFilter,omitnil,omitempty" name:"StatusFilter"`

	// <p>服务类型</p><p>枚举值：</p><ul><li>0： 微服务（默认）</li><li>1： MCP Server</li><li>2： AI Agent</li></ul>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeGovernanceServicesRequest struct {
	*tchttp.BaseRequest
	
	// <p>按照服务名过滤，精确匹配。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>按照命名空间过滤，精确匹配。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>使用元数据过滤，目前只支持一组元组数，若传了多条，只会使用第一条元数据过滤。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>偏移量，默认为0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>返回数量，默认为20，最大值为100。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>tse 实例 id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务所属部门。</p>
	Department *string `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>服务所属业务。</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>服务中实例的ip，用来过滤服务。</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>是否只查询存在健康实例的服务</p>
	OnlyExistHealthyInstance *bool `json:"OnlyExistHealthyInstance,omitnil,omitempty" name:"OnlyExistHealthyInstance"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *string `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// <p>过滤筛选条件</p>
	StatusFilter []*Filter `json:"StatusFilter,omitnil,omitempty" name:"StatusFilter"`

	// <p>服务类型</p><p>枚举值：</p><ul><li>0： 微服务（默认）</li><li>1： MCP Server</li><li>2： AI Agent</li></ul>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeGovernanceServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Name")
	delete(f, "Namespace")
	delete(f, "Metadatas")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "InstanceId")
	delete(f, "Department")
	delete(f, "Business")
	delete(f, "Host")
	delete(f, "OnlyExistHealthyInstance")
	delete(f, "SyncToGlobalRegistry")
	delete(f, "StatusFilter")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeGovernanceServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeGovernanceServicesResponseParams struct {
	// <p>服务数总量。</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>服务信息详情。</p>
	Content []*GovernanceService `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeGovernanceServicesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeGovernanceServicesResponseParams `json:"Response"`
}

func (r *DescribeGovernanceServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeGovernanceServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeInstanceInfoByIpResult struct {
	// 实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DescribeInstanceRegionInfo struct {
	// 引擎部署地域信息
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// 引擎在该地域的副本数
	Replica *int64 `json:"Replica,omitnil,omitempty" name:"Replica"`

	// 引擎在该地域的规格id
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// 客户端内网的网络信息
	IntranetVpcInfos []*VpcInfo `json:"IntranetVpcInfos,omitnil,omitempty" name:"IntranetVpcInfos"`

	// 控制台内网的网络信息
	ConsoleIntranetVpcInfos []*VpcInfo `json:"ConsoleIntranetVpcInfos,omitnil,omitempty" name:"ConsoleIntranetVpcInfos"`

	// 是否开公网
	EnableClientInternet *bool `json:"EnableClientInternet,omitnil,omitempty" name:"EnableClientInternet"`

	// 限流客户端内网的网络信息
	LimiterIntranetVpcInfos []*VpcInfo `json:"LimiterIntranetVpcInfos,omitnil,omitempty" name:"LimiterIntranetVpcInfos"`

	// 是否为主地域，仅在服务治理中心多地域有效
	MainRegion *bool `json:"MainRegion,omitnil,omitempty" name:"MainRegion"`

	// 该地域所在的EKS集群
	EKSClusterID *string `json:"EKSClusterID,omitnil,omitempty" name:"EKSClusterID"`
}

// Predefined struct for user
type DescribeInstanceTagInfosRequestParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

type DescribeInstanceTagInfosRequest struct {
	*tchttp.BaseRequest
	
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`
}

func (r *DescribeInstanceTagInfosRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceTagInfosRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeInstanceTagInfosRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeInstanceTagInfosResponseParams struct {
	// 实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 实例标签集合
	TagInfos []*InstanceTagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeInstanceTagInfosResponse struct {
	*tchttp.BaseResponse
	Response *DescribeInstanceTagInfosResponseParams `json:"Response"`
}

func (r *DescribeInstanceTagInfosResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeInstanceTagInfosResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeKongCORSResult struct {
	// 资源类型
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 资源id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 跨域 Origins
	Origins []*string `json:"Origins,omitnil,omitempty" name:"Origins"`

	// 跨域 Headers
	Headers []*string `json:"Headers,omitnil,omitempty" name:"Headers"`

	// 跨域 Methods
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// 跨域 ExposedHeaders
	ExposedHeaders []*string `json:"ExposedHeaders,omitnil,omitempty" name:"ExposedHeaders"`

	// 跨域OPTIONS请求缓存时间
	MaxAge *int64 `json:"MaxAge,omitnil,omitempty" name:"MaxAge"`

	// 跨域请求是否允许携带身份信息
	Credentials *bool `json:"Credentials,omitnil,omitempty" name:"Credentials"`

	// 跨域请求是否透传后端
	PreFlightContinue *bool `json:"PreFlightContinue,omitnil,omitempty" name:"PreFlightContinue"`
}

type DescribeKongIpRestrictionResult struct {
	// 访问控制插件绑定的资源类型：route | service
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 路由或服务的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 是否启用插件
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 访问控制类型：whiteList｜blackList
	// 注意：此字段可能返回 null，表示取不到有效值。
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// cidr｜ip
	// 注意：此字段可能返回 null，表示取不到有效值。
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

// Predefined struct for user
type DescribeNacosReplicasRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 副本列表Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 副本列表Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeNacosReplicasRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 副本列表Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 副本列表Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeNacosReplicasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNacosReplicasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNacosReplicasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNacosReplicasResponseParams struct {
	// 引擎实例副本信息
	Replicas []*NacosReplica `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// 副本个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNacosReplicasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNacosReplicasResponseParams `json:"Response"`
}

func (r *DescribeNacosReplicasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNacosReplicasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNacosServerInterfacesRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的列表个数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 返回的列表起始偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeNacosServerInterfacesRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的列表个数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 返回的列表起始偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeNacosServerInterfacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNacosServerInterfacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNacosServerInterfacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNacosServerInterfacesResponseParams struct {
	// 接口总个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 接口列表
	Content []*NacosServerInterface `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNacosServerInterfacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNacosServerInterfacesResponseParams `json:"Response"`
}

func (r *DescribeNacosServerInterfacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNacosServerInterfacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNativeGatewayServerGroupsRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 偏移量，默认为 0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为 20。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤参数，支持按照分组名称、分组ID（Name、GroupId）筛选
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeNativeGatewayServerGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 偏移量，默认为 0。
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 返回数量，默认为 20。
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 过滤参数，支持按照分组名称、分组ID（Name、GroupId）筛选
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeNativeGatewayServerGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNativeGatewayServerGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Offset")
	delete(f, "Limit")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNativeGatewayServerGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNativeGatewayServerGroupsResponseParams struct {
	// 分组列表信息
	Result *NativeGatewayServerGroups `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNativeGatewayServerGroupsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNativeGatewayServerGroupsResponseParams `json:"Response"`
}

func (r *DescribeNativeGatewayServerGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNativeGatewayServerGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNativeGatewayServiceSourcesRequestParams struct {
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 单页条数，最大100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务来源ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源实例名称，模糊搜索
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 微服务引擎类型：TSE-Nacos｜TSE-Consul｜TSE-PolarisMesh｜Customer-Nacos｜Customer-Consul｜Customer-PolarisMesh
	SourceTypes []*string `json:"SourceTypes,omitnil,omitempty" name:"SourceTypes"`

	// 排序字段类型，当前仅支持SourceName
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序类型，AES/DESC
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

type DescribeNativeGatewayServiceSourcesRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 单页条数，最大100
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 分页偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 服务来源ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源实例名称，模糊搜索
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 微服务引擎类型：TSE-Nacos｜TSE-Consul｜TSE-PolarisMesh｜Customer-Nacos｜Customer-Consul｜Customer-PolarisMesh
	SourceTypes []*string `json:"SourceTypes,omitnil,omitempty" name:"SourceTypes"`

	// 排序字段类型，当前仅支持SourceName
	OrderField *string `json:"OrderField,omitnil,omitempty" name:"OrderField"`

	// 排序类型，AES/DESC
	OrderType *string `json:"OrderType,omitnil,omitempty" name:"OrderType"`
}

func (r *DescribeNativeGatewayServiceSourcesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNativeGatewayServiceSourcesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayID")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "SourceID")
	delete(f, "SourceName")
	delete(f, "SourceTypes")
	delete(f, "OrderField")
	delete(f, "OrderType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeNativeGatewayServiceSourcesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeNativeGatewayServiceSourcesResponseParams struct {
	// 总实例数
	Total *uint64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 服务来源实例列表
	List []*NativeGatewayServiceSourceItem `json:"List,omitnil,omitempty" name:"List"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeNativeGatewayServiceSourcesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeNativeGatewayServiceSourcesResponseParams `json:"Response"`
}

func (r *DescribeNativeGatewayServiceSourcesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeNativeGatewayServiceSourcesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOneCloudNativeAPIGatewayServiceRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DescribeOneCloudNativeAPIGatewayServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名字，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DescribeOneCloudNativeAPIGatewayServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOneCloudNativeAPIGatewayServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeOneCloudNativeAPIGatewayServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeOneCloudNativeAPIGatewayServiceResponseParams struct {
	// 无
	Result *KongServiceDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeOneCloudNativeAPIGatewayServiceResponse struct {
	*tchttp.BaseResponse
	Response *DescribeOneCloudNativeAPIGatewayServiceResponseParams `json:"Response"`
}

func (r *DescribeOneCloudNativeAPIGatewayServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeOneCloudNativeAPIGatewayServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicAddressConfigRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 查询该分组的公网信息，不传则查询实例所有的公网负载均衡信息
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DescribePublicAddressConfigRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 查询该分组的公网信息，不传则查询实例所有的公网负载均衡信息
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DescribePublicAddressConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicAddressConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePublicAddressConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicAddressConfigResponseParams struct {
	// 公网地址信息
	Result *DescribePublicAddressConfigResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePublicAddressConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribePublicAddressConfigResponseParams `json:"Response"`
}

func (r *DescribePublicAddressConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicAddressConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribePublicAddressConfigResult struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 公网地址信息
	ConfigList []*PublicAddressConfig `json:"ConfigList,omitnil,omitempty" name:"ConfigList"`

	// 总个数	
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

// Predefined struct for user
type DescribePublicNetworkRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网络ID
	NetworkId *string `json:"NetworkId,omitnil,omitempty" name:"NetworkId"`
}

type DescribePublicNetworkRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网络ID
	NetworkId *string `json:"NetworkId,omitnil,omitempty" name:"NetworkId"`
}

func (r *DescribePublicNetworkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicNetworkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "NetworkId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribePublicNetworkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribePublicNetworkResponseParams struct {
	// 获取云原生API网关公网详情响应结果。
	Result *DescribePublicNetworkResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribePublicNetworkResponse struct {
	*tchttp.BaseResponse
	Response *DescribePublicNetworkResponseParams `json:"Response"`
}

func (r *DescribePublicNetworkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribePublicNetworkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribePublicNetworkResult struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组ID
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 客户端公网信息
	PublicNetwork *CloudNativeAPIGatewayConfig `json:"PublicNetwork,omitnil,omitempty" name:"PublicNetwork"`
}

// Predefined struct for user
type DescribeSREInstanceAccessAddressRequestParams struct {
	// 注册引擎实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// VPC ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 引擎其他组件名称（pushgateway、polaris-limiter）
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`

	// 部署地域
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`
}

type DescribeSREInstanceAccessAddressRequest struct {
	*tchttp.BaseRequest
	
	// 注册引擎实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// VPC ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 引擎其他组件名称（pushgateway、polaris-limiter）
	Workload *string `json:"Workload,omitnil,omitempty" name:"Workload"`

	// 部署地域
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`
}

func (r *DescribeSREInstanceAccessAddressRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSREInstanceAccessAddressRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "VpcId")
	delete(f, "SubnetId")
	delete(f, "Workload")
	delete(f, "EngineRegion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSREInstanceAccessAddressRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSREInstanceAccessAddressResponseParams struct {
	// 内网访问地址
	IntranetAddress *string `json:"IntranetAddress,omitnil,omitempty" name:"IntranetAddress"`

	// 公网访问地址
	InternetAddress *string `json:"InternetAddress,omitnil,omitempty" name:"InternetAddress"`

	// apollo多环境公网ip
	EnvAddressInfos []*EnvAddressInfo `json:"EnvAddressInfos,omitnil,omitempty" name:"EnvAddressInfos"`

	// 控制台公网访问地址
	ConsoleInternetAddress *string `json:"ConsoleInternetAddress,omitnil,omitempty" name:"ConsoleInternetAddress"`

	// 控制台内网访问地址
	ConsoleIntranetAddress *string `json:"ConsoleIntranetAddress,omitnil,omitempty" name:"ConsoleIntranetAddress"`

	// 客户端公网带宽
	InternetBandWidth *int64 `json:"InternetBandWidth,omitnil,omitempty" name:"InternetBandWidth"`

	// 控制台公网带宽
	ConsoleInternetBandWidth *int64 `json:"ConsoleInternetBandWidth,omitnil,omitempty" name:"ConsoleInternetBandWidth"`

	// 北极星限流server节点接入IP
	// 注意：此字段可能返回 null，表示取不到有效值。
	LimiterAddressInfos []*PolarisLimiterAddress `json:"LimiterAddressInfos,omitnil,omitempty" name:"LimiterAddressInfos"`

	// InternetAddress 的公网 CLB 多可用区信息
	CLBMultiRegion *CLBMultiRegion `json:"CLBMultiRegion,omitnil,omitempty" name:"CLBMultiRegion"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSREInstanceAccessAddressResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSREInstanceAccessAddressResponseParams `json:"Response"`
}

func (r *DescribeSREInstanceAccessAddressResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSREInstanceAccessAddressResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSREInstancesRequestParams struct {
	// 请求过滤参数
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 翻页单页查询限制数量[0,1000], 默认值0
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页单页偏移量，默认值0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询类型
	QueryType *string `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// 调用方来源
	QuerySource *string `json:"QuerySource,omitnil,omitempty" name:"QuerySource"`
}

type DescribeSREInstancesRequest struct {
	*tchttp.BaseRequest
	
	// 请求过滤参数
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 翻页单页查询限制数量[0,1000], 默认值0
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 翻页单页偏移量，默认值0
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 查询类型
	QueryType *string `json:"QueryType,omitnil,omitempty" name:"QueryType"`

	// 调用方来源
	QuerySource *string `json:"QuerySource,omitnil,omitempty" name:"QuerySource"`
}

func (r *DescribeSREInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSREInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Filters")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "QueryType")
	delete(f, "QuerySource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeSREInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeSREInstancesResponseParams struct {
	// 总数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 实例记录
	Content []*SREInstance `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeSREInstancesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeSREInstancesResponseParams `json:"Response"`
}

func (r *DescribeSREInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeSREInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUpstreamHealthCheckConfigRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type DescribeUpstreamHealthCheckConfigRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *DescribeUpstreamHealthCheckConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUpstreamHealthCheckConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeUpstreamHealthCheckConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeUpstreamHealthCheckConfigResponseParams struct {
	// 健康检查配置
	Result *UpstreamHealthCheckConfig `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeUpstreamHealthCheckConfigResponse struct {
	*tchttp.BaseResponse
	Response *DescribeUpstreamHealthCheckConfigResponseParams `json:"Response"`
}

func (r *DescribeUpstreamHealthCheckConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeUpstreamHealthCheckConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafDomainsRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeWafDomainsRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeWafDomainsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafDomainsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWafDomainsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafDomainsResponseParams struct {
	// 已被 WAF 防护域名
	Result *DescribeWafDomainsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWafDomainsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWafDomainsResponseParams `json:"Response"`
}

func (r *DescribeWafDomainsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafDomainsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeWafDomainsResult struct {
	// WAF防护域名列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Domains []*string `json:"Domains,omitnil,omitempty" name:"Domains"`
}

// Predefined struct for user
type DescribeWafProtectionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象
	//
	// Deprecated: Type is deprecated.
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 防护资源类型列表，支持查询多个类型（Global、Service、Route、Object）。为空时，默认查询Global类型。
	TypeList []*string `json:"TypeList,omitnil,omitempty" name:"TypeList"`
}

type DescribeWafProtectionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 防护资源类型列表，支持查询多个类型（Global、Service、Route、Object）。为空时，默认查询Global类型。
	TypeList []*string `json:"TypeList,omitnil,omitempty" name:"TypeList"`
}

func (r *DescribeWafProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Type")
	delete(f, "TypeList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeWafProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeWafProtectionResponseParams struct {
	// 保护状态
	Result *DescribeWafProtectionResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeWafProtectionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeWafProtectionResponseParams `json:"Response"`
}

func (r *DescribeWafProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeWafProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type DescribeWafProtectionResult struct {
	// 全局防护状态
	GlobalStatus *string `json:"GlobalStatus,omitnil,omitempty" name:"GlobalStatus"`

	// 服务防护状态
	ServicesStatus []*ServiceWafStatus `json:"ServicesStatus,omitnil,omitempty" name:"ServicesStatus"`

	// 路由防护状态
	RouteStatus []*RouteWafStatus `json:"RouteStatus,omitnil,omitempty" name:"RouteStatus"`

	// 对象防护状态
	ObjectStatus *string `json:"ObjectStatus,omitnil,omitempty" name:"ObjectStatus"`
}

// Predefined struct for user
type DescribeZookeeperReplicasRequestParams struct {
	// 注册引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 副本列表Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 副本列表Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeZookeeperReplicasRequest struct {
	*tchttp.BaseRequest
	
	// 注册引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 副本列表Limit
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 副本列表Offset
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeZookeeperReplicasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZookeeperReplicasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZookeeperReplicasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZookeeperReplicasResponseParams struct {
	// 注册引擎实例副本信息
	Replicas []*ZookeeperReplica `json:"Replicas,omitnil,omitempty" name:"Replicas"`

	// 副本个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZookeeperReplicasResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZookeeperReplicasResponseParams `json:"Response"`
}

func (r *DescribeZookeeperReplicasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZookeeperReplicasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZookeeperServerInterfacesRequestParams struct {
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的列表个数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 返回的列表起始偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeZookeeperServerInterfacesRequest struct {
	*tchttp.BaseRequest
	
	// 实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 返回的列表个数
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// 返回的列表起始偏移量
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeZookeeperServerInterfacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZookeeperServerInterfacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeZookeeperServerInterfacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeZookeeperServerInterfacesResponseParams struct {
	// 接口总个数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 接口列表
	Content []*ZookeeperServerInterface `json:"Content,omitnil,omitempty" name:"Content"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeZookeeperServerInterfacesResponse struct {
	*tchttp.BaseResponse
	Response *DescribeZookeeperServerInterfacesResponseParams `json:"Response"`
}

func (r *DescribeZookeeperServerInterfacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeZookeeperServerInterfacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type EngineAdmin struct {
	// 控制台初始用户名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 控制台初始密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 引擎接口的管理员 Token
	Token *string `json:"Token,omitnil,omitempty" name:"Token"`
}

type EngineRegionInfo struct {
	// 引擎节点所在地域
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// 此地域节点分配数量
	Replica *int64 `json:"Replica,omitnil,omitempty" name:"Replica"`

	// 集群网络信息
	VpcInfos []*VpcInfo `json:"VpcInfos,omitnil,omitempty" name:"VpcInfos"`

	// Polaris: 是否为主地域
	// Zookeeper: 是否为Leader固定地域
	MainRegion *bool `json:"MainRegion,omitnil,omitempty" name:"MainRegion"`

	// 引擎规格ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`
}

type EnvAddressInfo struct {
	// 环境名
	EnvName *string `json:"EnvName,omitnil,omitempty" name:"EnvName"`

	// 是否开启config公网
	EnableConfigInternet *bool `json:"EnableConfigInternet,omitnil,omitempty" name:"EnableConfigInternet"`

	// config公网ip
	ConfigInternetServiceIp *string `json:"ConfigInternetServiceIp,omitnil,omitempty" name:"ConfigInternetServiceIp"`

	// config内网访问地址
	ConfigIntranetAddress *string `json:"ConfigIntranetAddress,omitnil,omitempty" name:"ConfigIntranetAddress"`

	// 是否开启config内网clb
	EnableConfigIntranet *bool `json:"EnableConfigIntranet,omitnil,omitempty" name:"EnableConfigIntranet"`

	// 客户端公网带宽
	InternetBandWidth *int64 `json:"InternetBandWidth,omitnil,omitempty" name:"InternetBandWidth"`

	// 客户端公网CLB多可用区信息
	CLBMultiRegion *CLBMultiRegion `json:"CLBMultiRegion,omitnil,omitempty" name:"CLBMultiRegion"`
}

type EnvInfo struct {
	// 环境名称
	EnvName *string `json:"EnvName,omitnil,omitempty" name:"EnvName"`

	// 环境对应的网络信息
	VpcInfos []*VpcInfo `json:"VpcInfos,omitnil,omitempty" name:"VpcInfos"`

	// 云硬盘容量
	StorageCapacity *int64 `json:"StorageCapacity,omitnil,omitempty" name:"StorageCapacity"`

	// 运行状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// Admin service 访问地址
	AdminServiceIp *string `json:"AdminServiceIp,omitnil,omitempty" name:"AdminServiceIp"`

	// Config service访问地址
	ConfigServiceIp *string `json:"ConfigServiceIp,omitnil,omitempty" name:"ConfigServiceIp"`

	// 是否开启config-server公网
	EnableConfigInternet *bool `json:"EnableConfigInternet,omitnil,omitempty" name:"EnableConfigInternet"`

	// config-server公网访问地址
	ConfigInternetServiceIp *string `json:"ConfigInternetServiceIp,omitnil,omitempty" name:"ConfigInternetServiceIp"`

	// 规格ID
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// 环境的节点数
	EnvReplica *int64 `json:"EnvReplica,omitnil,omitempty" name:"EnvReplica"`

	// 环境运行的节点数
	RunningCount *int64 `json:"RunningCount,omitnil,omitempty" name:"RunningCount"`

	// 环境别名
	AliasEnvName *string `json:"AliasEnvName,omitnil,omitempty" name:"AliasEnvName"`

	// 环境描述
	EnvDesc *string `json:"EnvDesc,omitnil,omitempty" name:"EnvDesc"`

	// 客户端带宽
	ClientBandWidth *uint64 `json:"ClientBandWidth,omitnil,omitempty" name:"ClientBandWidth"`

	// 客户端内网开关
	EnableConfigIntranet *bool `json:"EnableConfigIntranet,omitnil,omitempty" name:"EnableConfigIntranet"`
}

// Predefined struct for user
type ExportAIGWCustomGuardrailHitsRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>导出起始时间，Unix 秒级时间戳</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>导出结束时间，Unix 秒级时间戳</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>审核记录过滤条件</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>导出格式：csv 或 json；默认 csv</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

type ExportAIGWCustomGuardrailHitsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>导出起始时间，Unix 秒级时间戳</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>导出结束时间，Unix 秒级时间戳</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>审核记录过滤条件</p>
	Filters []*CustomGuardrailHitFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>导出格式：csv 或 json；默认 csv</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`
}

func (r *ExportAIGWCustomGuardrailHitsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportAIGWCustomGuardrailHitsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Filters")
	delete(f, "Format")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ExportAIGWCustomGuardrailHitsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ExportAIGWCustomGuardrailHitsResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *ExportAIGWCustomGuardrailHitsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ExportAIGWCustomGuardrailHitsResponse struct {
	*tchttp.BaseResponse
	Response *ExportAIGWCustomGuardrailHitsResponseParams `json:"Response"`
}

func (r *ExportAIGWCustomGuardrailHitsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ExportAIGWCustomGuardrailHitsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ExportAIGWCustomGuardrailHitsResult struct {
	// <p>实际导出格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>实际编码进导出内容的审核记录数，最多 1000。</p>
	RowCount *int64 `json:"RowCount,omitnil,omitempty" name:"RowCount"`

	// <p>是否达到单次最多 1000 条的导出截断条件；true 时可能还有更多记录，可缩小时间范围后分别导出。</p>
	Truncated *bool `json:"Truncated,omitnil,omitempty" name:"Truncated"`

	// <p>CSV/JSON 文件内容的 Base64 编码字符串，需 Base64 解码后保存，不是下载 URL。</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`
}

type ExtendedMetadata struct {
	// <p>枚举类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>agent参数</p>
	AgentSkill *AgentSkill `json:"AgentSkill,omitnil,omitempty" name:"AgentSkill"`
}

type ExternalRedis struct {
	// redis ip
	RedisHost *string `json:"RedisHost,omitnil,omitempty" name:"RedisHost"`

	// redis密码
	RedisPassword *string `json:"RedisPassword,omitnil,omitempty" name:"RedisPassword"`

	// redis端口
	RedisPort *int64 `json:"RedisPort,omitnil,omitempty" name:"RedisPort"`

	// 超时时间  ms
	RedisTimeout *int64 `json:"RedisTimeout,omitnil,omitempty" name:"RedisTimeout"`
}

type Filter struct {
	// <p>过滤参数名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤参数值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type GatewayInstanceSchemeAndPorts struct {
	// 端口协议，可选HTTP、HTTPS、TCP和UDP
	Scheme *string `json:"Scheme,omitnil,omitempty" name:"Scheme"`

	// 端口列表
	PortList []*uint64 `json:"PortList,omitnil,omitempty" name:"PortList"`
}

type GatewayServices struct {
	// 服务列表
	ServiceList []*KongServiceLightPreview `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`

	// 结果总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type GovernanceAlias struct {
	// 服务别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名指向的服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名指向的服务命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名的描述信息
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// 服务别名创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 服务别名修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 服务别名ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 该服务别名是否可以编辑
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// 元数据信息
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`
}

type GovernanceInstance struct {
	// 实例id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 实例所在服务名。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例所在命名空间名。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 实例ip地址。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 实例端口信息。
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 通信协议。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 版本信息。
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 负载均衡权重。
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 是否开启健康检查。
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// 实例是否健康。
	Healthy *bool `json:"Healthy,omitnil,omitempty" name:"Healthy"`

	// 实例是否隔离。
	Isolate *bool `json:"Isolate,omitnil,omitempty" name:"Isolate"`

	// 实例创建时间。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 实例修改时间。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 元数据数组。
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// 上报心跳间隔。
	Ttl *uint64 `json:"Ttl,omitnil,omitempty" name:"Ttl"`

	// 版本信息。
	InstanceVersion *string `json:"InstanceVersion,omitnil,omitempty" name:"InstanceVersion"`

	// 状态信息
	HealthStatus *string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// 描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type GovernanceInstanceInput struct {
	// 实例所在服务名。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例服务所在命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 实例负载均衡权重信息。不填默认为100。
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 实例默认健康信息。不填默认为健康。
	Healthy *bool `json:"Healthy,omitnil,omitempty" name:"Healthy"`

	// 实例隔离信息。不填默认为非隔离。
	Isolate *bool `json:"Isolate,omitnil,omitempty" name:"Isolate"`

	// 实例ip。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 实例监听端口。
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 实例使用协议。不填默认为空。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 实例版本。不填默认为空。
	InstanceVersion *string `json:"InstanceVersion,omitnil,omitempty" name:"InstanceVersion"`

	// 是否启用健康检查。不填默认不启用。
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// 上报心跳时间间隔。若 EnableHealthCheck 为不启用，则此参数不生效；若 EnableHealthCheck 启用，此参数不填，则默认 ttl 为 5s。
	Ttl *uint64 `json:"Ttl,omitnil,omitempty" name:"Ttl"`
}

type GovernanceInstanceUpdate struct {
	// 实例所在服务名。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例服务所在命名空间。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 实例负载均衡权重信息。不填默认为100。
	Weight *uint64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// 实例默认健康信息。不填默认为健康。
	Healthy *bool `json:"Healthy,omitnil,omitempty" name:"Healthy"`

	// 实例隔离信息。不填默认为非隔离。
	Isolate *bool `json:"Isolate,omitnil,omitempty" name:"Isolate"`

	// 实例ip。
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 实例监听端口。
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// 实例使用协议。不填默认为空。
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 实例版本。不填默认为空。
	InstanceVersion *string `json:"InstanceVersion,omitnil,omitempty" name:"InstanceVersion"`

	// 是否启用健康检查。不填默认不启用。
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// 上报心跳时间间隔。若 EnableHealthCheck 为不启用，则此参数不生效；若 EnableHealthCheck 启用，此参数不填，则默认 ttl 为 5s。
	Ttl *uint64 `json:"Ttl,omitnil,omitempty" name:"Ttl"`

	// 治理中心服务实例id。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 元数据信息。
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`
}

type GovernanceInterfaceDescription struct {
	// 契约接口ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 方法名称
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// 路径/接口名称
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 内容
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 创建来源
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// 信息摘要
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 接口名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type GovernanceLaneGroup struct {
	// 泳道名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 泳道组ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 泳道入口服务列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrafficEntries []*LaneTrafficEntry `json:"TrafficEntries,omitnil,omitempty" name:"TrafficEntries"`

	// 泳道服务列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Destinations []*GovernanceServiceDestination `json:"Destinations,omitnil,omitempty" name:"Destinations"`

	// 泳道组描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 该泳道组下的所有泳道规则列表
	// 注意：此字段可能返回 null，表示取不到有效值。
	Rules []*GovernanceLaneRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// 规则内容摘要
	// 注意：此字段可能返回 null，表示取不到有效值。
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 规则一致性状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Consistency *string `json:"Consistency,omitnil,omitempty" name:"Consistency"`
}

type GovernanceLaneRule struct {
	// 泳道规则ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 泳道名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 泳道所属泳道组
	// 注意：此字段可能返回 null，表示取不到有效值。
	LaneGroup *string `json:"LaneGroup,omitnil,omitempty" name:"LaneGroup"`

	// 泳道规则启用状态
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// 流量标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrafficLabels []*Argument `json:"TrafficLabels,omitnil,omitempty" name:"TrafficLabels"`

	// 多个流量标签匹配方式
	// AND：与
	// OR：或
	// 注意：此字段可能返回 null，表示取不到有效值。
	TrafficMatchMode *string `json:"TrafficMatchMode,omitnil,omitempty" name:"TrafficMatchMode"`

	// 泳道匹配方式
	// STRICT：严格匹配
	// PERMISSIVE：宽松匹配
	// 注意：此字段可能返回 null，表示取不到有效值。
	LaneMatchMode *string `json:"LaneMatchMode,omitnil,omitempty" name:"LaneMatchMode"`

	// 泳道灰度规则
	TrafficGray *TrafficGray `json:"TrafficGray,omitnil,omitempty" name:"TrafficGray"`

	// 泳道规则描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 泳道标签内容
	// 注意：此字段可能返回 null，表示取不到有效值。
	LaneLabelValue *string `json:"LaneLabelValue,omitnil,omitempty" name:"LaneLabelValue"`

	// 创建时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 启用时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	EnableTime *string `json:"EnableTime,omitnil,omitempty" name:"EnableTime"`

	// 修改时间
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 泳道规则优先级
	// 注意：此字段可能返回 null，表示取不到有效值。
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 规则摘要
	// 注意：此字段可能返回 null，表示取不到有效值。
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`
}

type GovernanceNamespace struct {
	// <p>命名空间名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>命名空间描述信息。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间。</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>命名空间下总服务数据量</p>
	TotalServiceCount *int64 `json:"TotalServiceCount,omitnil,omitempty" name:"TotalServiceCount"`

	// <p>命名空间下总健康实例数量</p>
	TotalHealthInstanceCount *int64 `json:"TotalHealthInstanceCount,omitnil,omitempty" name:"TotalHealthInstanceCount"`

	// <p>命名空间下总实例数量</p>
	TotalInstanceCount *int64 `json:"TotalInstanceCount,omitnil,omitempty" name:"TotalInstanceCount"`

	// <p>命名空间ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否可以编辑</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>可以操作此命名空间的用户ID列表</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>可以操作此命名空间的用户组ID列表</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>移除可以操作此命名空间的用户ID列表</p>
	RemoveUserIds []*string `json:"RemoveUserIds,omitnil,omitempty" name:"RemoveUserIds"`

	// <p>移除可以操作此命名空间的用户组ID列表</p>
	RemoveGroupIds []*string `json:"RemoveGroupIds,omitnil,omitempty" name:"RemoveGroupIds"`

	// <p>该命名空间下的服务对哪些命名空间可见</p>
	ServiceExportTo []*string `json:"ServiceExportTo,omitnil,omitempty" name:"ServiceExportTo"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *bool `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// <p>元数据</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`
}

type GovernanceNamespaceInput struct {
	// <p>命名空间名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>描述信息。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>新增的可以操作此命名空间的用户ID列表</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>新增的可以操作此命名空间的用户组ID列表</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>移除可以操作此命名空间的用户ID列表</p>
	RemoveUserIds []*string `json:"RemoveUserIds,omitnil,omitempty" name:"RemoveUserIds"`

	// <p>移除可以操作此命名空间的用户组ID列表</p>
	RemoveGroupIds []*string `json:"RemoveGroupIds,omitnil,omitempty" name:"RemoveGroupIds"`

	// <p>该命名空间下的服务对哪些命名空间下可见，<br>1、为空或者不填写，表示仅当前命名空间可见<br>2、列表内容仅一个元素，且为字符 *，表示所有命名空间可见（包括新增）<br>3、列表内容为部份命名空间名称，则只对这些命名空间下可见</p>
	ServiceExportTo []*string `json:"ServiceExportTo,omitnil,omitempty" name:"ServiceExportTo"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *bool `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`
}

type GovernanceService struct {
	// <p>服务名称。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>命名空间名称。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>元数据信息数组。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>描述信息。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>创建时间。</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间。</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>服务所属部门。</p>
	Department *string `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>服务所属业务。</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>健康服务实例数</p>
	HealthyInstanceCount *uint64 `json:"HealthyInstanceCount,omitnil,omitempty" name:"HealthyInstanceCount"`

	// <p>服务实例总数</p>
	TotalInstanceCount *uint64 `json:"TotalInstanceCount,omitnil,omitempty" name:"TotalInstanceCount"`

	// <p>服务ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>是否可以编辑</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>可以编辑该资源的用户ID</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>可以编辑该资源的用户组ID</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>移除可以编辑该资源的用户ID</p>
	RemoveUserIds []*string `json:"RemoveUserIds,omitnil,omitempty" name:"RemoveUserIds"`

	// <p>移除可以编辑该资源的用户组ID</p>
	RemoveGroupIds []*string `json:"RemoveGroupIds,omitnil,omitempty" name:"RemoveGroupIds"`

	// <p>该服务对哪些命名空间可见</p>
	ExportTo []*string `json:"ExportTo,omitnil,omitempty" name:"ExportTo"`

	// <p>该服务信息摘要签名</p>
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *bool `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// <p>隔离实例数</p>
	IsolateInstanceCount *uint64 `json:"IsolateInstanceCount,omitnil,omitempty" name:"IsolateInstanceCount"`

	// <p>服务健康状态</p>
	ServiceStatus *int64 `json:"ServiceStatus,omitnil,omitempty" name:"ServiceStatus"`

	// <p>服务类型</p><p>枚举值：</p><ul><li>0： 微服务（默认）</li><li>1： MCP Server</li><li>2： AI Agent</li></ul>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>服务元数据</p>
	ExtendedMetadata []*ExtendedMetadata `json:"ExtendedMetadata,omitnil,omitempty" name:"ExtendedMetadata"`
}

type GovernanceServiceContract struct {
	// 契约名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 所属服务命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 契约ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 所属服务名称
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 版本
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 信息摘要
	Revision *string `json:"Revision,omitnil,omitempty" name:"Revision"`

	// 额外内容描述
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 契约接口列表
	Interfaces []*GovernanceInterfaceDescription `json:"Interfaces,omitnil,omitempty" name:"Interfaces"`

	// 元数据
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`
}

type GovernanceServiceContractVersion struct {
	// 契约版本
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`

	// 契约名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 唯一名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`
}

type GovernanceServiceDestination struct {
	// 命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Labels []*RoutingDestinationRuleLabel `json:"Labels,omitnil,omitempty" name:"Labels"`
}

type GovernanceServiceInput struct {
	// <p>服务名。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>服务所属命名空间。</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务描述信息。</p>
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`

	// <p>服务元数据。</p>
	Metadatas []*Metadata `json:"Metadatas,omitnil,omitempty" name:"Metadatas"`

	// <p>服务所属部门。</p>
	Department *string `json:"Department,omitnil,omitempty" name:"Department"`

	// <p>服务所属业务。</p>
	Business *string `json:"Business,omitnil,omitempty" name:"Business"`

	// <p>被添加进来可以操作此命名空间的用户ID列表</p>
	UserIds []*string `json:"UserIds,omitnil,omitempty" name:"UserIds"`

	// <p>被添加进来可以操作此命名空间的用户组ID列表</p>
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`

	// <p>从操作此命名空间的用户组ID列表被移除的ID列表</p>
	RemoveUserIds []*string `json:"RemoveUserIds,omitnil,omitempty" name:"RemoveUserIds"`

	// <p>从可以操作此命名空间的用户组ID列表中被移除的ID列表</p>
	RemoveGroupIds []*string `json:"RemoveGroupIds,omitnil,omitempty" name:"RemoveGroupIds"`

	// <p>该服务对哪些命名空间可见</p>
	ExportTo []*string `json:"ExportTo,omitnil,omitempty" name:"ExportTo"`

	// <p>是否开启同步到全局注册中心</p>
	SyncToGlobalRegistry *bool `json:"SyncToGlobalRegistry,omitnil,omitempty" name:"SyncToGlobalRegistry"`

	// <p>服务类型</p><p>枚举值：</p><ul><li>0： 微服务（默认）</li><li>1： MCP Server</li><li>2： AI Agent</li></ul><p>默认值：0</p>
	Type *uint64 `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>拓展服务元数据</p>
	ExtendedMetadata []*ExtendedMetadata `json:"ExtendedMetadata,omitnil,omitempty" name:"ExtendedMetadata"`
}

type HostCertStatus struct {
	// <p>域名</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>证书状态</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>证书 ID</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>证书来源：ssl=可跳 / native=不可跳</p>
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`
}

type InstancePort struct {
	// 监听的 http 端口范围。
	HttpPort *string `json:"HttpPort,omitnil,omitempty" name:"HttpPort"`

	// 监听的 https 端口范围。
	HttpsPort *string `json:"HttpsPort,omitnil,omitempty" name:"HttpsPort"`

	// 监听的 tcp 端口范围。
	TcpPort *string `json:"TcpPort,omitnil,omitempty" name:"TcpPort"`

	// 监听的 udp 端口范围。
	UdpPort *string `json:"UdpPort,omitnil,omitempty" name:"UdpPort"`
}

type InstanceTagInfo struct {
	// 标签键
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// 标签值
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type InternetConfig struct {
	// 公网地址版本，可选："IPV4" | "IPV6" 。不填默认 IPV4 。
	InternetAddressVersion *string `json:"InternetAddressVersion,omitnil,omitempty" name:"InternetAddressVersion"`

	// 公网付费类型，当前仅可选："BANDWIDTH"。不填默认为 "BANDWIDTH"
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// 公网带宽。
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 负载均衡描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 负载均衡的规格类型，支持clb.c2.medium、clb.c3.small、clb.c3.medium、clb.c4.small、clb.c4.medium、clb.c4.large、clb.c4.xlarge，不传为共享型。
	SlaType *string `json:"SlaType,omitnil,omitempty" name:"SlaType"`

	// 负载均衡是否多可用区
	MultiZoneFlag *bool `json:"MultiZoneFlag,omitnil,omitempty" name:"MultiZoneFlag"`

	// 主可用区
	MasterZoneId *string `json:"MasterZoneId,omitnil,omitempty" name:"MasterZoneId"`

	// 备可用区
	SlaveZoneId *string `json:"SlaveZoneId,omitnil,omitempty" name:"SlaveZoneId"`
}

type KVMapping struct {
	// 键值映射的键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 键值映射的值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KVPair struct {
	// 键
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KeyValue struct {
	// 条件的Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 条件的Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KongActiveHealthCheck struct {
	// <p>主动健康检查健康探测间隔，单位：秒，0表示不开启</p>
	HealthyInterval *uint64 `json:"HealthyInterval,omitnil,omitempty" name:"HealthyInterval"`

	// <p>主动健康检查异常探测间隔，单位：秒，0表示不开启</p>
	UnHealthyInterval *uint64 `json:"UnHealthyInterval,omitnil,omitempty" name:"UnHealthyInterval"`

	// <p>在 GET HTTP 请求中使用的路径，以作为主动运行状况检查的探测器运行。默认： ”/”。</p>
	HttpPath *string `json:"HttpPath,omitnil,omitempty" name:"HttpPath"`

	// <p>GET HTTP 请求的超时时间，单位：秒。默认 60。</p>
	Timeout *float64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>Host头</p>
	HostHeader *string `json:"HostHeader,omitnil,omitempty" name:"HostHeader"`
}

type KongCertificate struct {
	// 无
	Cert *KongCertificatesPreview `json:"Cert,omitnil,omitempty" name:"Cert"`
}

type KongCertificatesList struct {
	// 证书列表总数
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// 无
	// 注意：此字段可能返回 null，表示取不到有效值。
	CertificatesList []*KongCertificatesPreview `json:"CertificatesList,omitnil,omitempty" name:"CertificatesList"`

	// 证书列表总页数
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Pages is deprecated.
	Pages *int64 `json:"Pages,omitnil,omitempty" name:"Pages"`
}

type KongCertificatesPreview struct {
	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>证书状态：expired(已过期)<br>                   active(生效中)</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>证书pem格式</p>
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// <p>证书私钥</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书过期时间</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>证书上传时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>证书签发时间</p>
	IssueTime *string `json:"IssueTime,omitnil,omitempty" name:"IssueTime"`

	// <p>证书来源：native(kong自定义证书)<br>                    ssl(ssl平台证书)</p>
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`

	// <p>ssl平台证书Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书被引用的次数</p>
	ReferCount *uint64 `json:"ReferCount,omitnil,omitempty" name:"ReferCount"`
}

type KongPassiveHealthCheck struct {
	// 后端target协议类型，被动健康检查支持http和tcp，主动健康检查支持http
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type KongRoutePreview struct {
	// <p>服务ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>服务名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>HTTP 方法列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路径列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>域名列表。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>协议列表。</p>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>是否保留 Host 头。</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>HTTPS 重定向状态码。</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>是否去除匹配的路径前缀。</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>创建时间。</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>是否开启了强制HTTPS</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: ForceHttps is deprecated.
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>服务名</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>服务ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>目的端口</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>路由匹配的 Headers 键值列表</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>是否缓存请求body，默认true</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>是否缓存响应body，默认true</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>正则优先级</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>querystring参数</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>路由来源</p>
	RouteSource *string `json:"RouteSource,omitnil,omitempty" name:"RouteSource"`

	// <p>用户绑定的业务标签（路由/服务标签分组能力，不含 Kong 内部 tag）。未绑定时字段为空数组或不返回。关联需求：路由/服务标签分组管理</p>
	Tags []*KongUserTagKV `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>超时时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>路由超时配置的来源。</p>
	TimeoutSource *string `json:"TimeoutSource,omitnil,omitempty" name:"TimeoutSource"`

	// <p>路由各 Host 的证书状态列表</p>
	HostCerts []*HostCertStatus `json:"HostCerts,omitnil,omitempty" name:"HostCerts"`

	// <p>熔断标识：路由 route/inherited，服务 service；空串/缺失=无标识</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BreakerBadge *string `json:"BreakerBadge,omitnil,omitempty" name:"BreakerBadge"`
}

type KongServiceDetail struct {
	// 服务ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 服务名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 后端协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 后端路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 后端延时，单位ms
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 重试次数
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// 后端配置
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 后端类型
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 是否可编辑
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// 创建时间
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`
}

type KongServiceLightPreview struct {
	// 服务ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 服务名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 后端配置
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 后端类型
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 创建时间
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// 请求路径
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// 后端协议
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 重试次数
	Retries *uint64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 后端延时，单位ms
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

type KongServicePreview struct {
	// <p>服务ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>服务名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>后端配置</p>
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>后端类型</p>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>是否可编辑</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>请求路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>该服务是否有服务级熔断策略。service=有，前端显示 [熔断]；空字符串=无，不显示</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	BreakerBadge *string `json:"BreakerBadge,omitnil,omitempty" name:"BreakerBadge"`

	// <p>该服务是否被别的熔断策略当作降级目标。referenced=被至少一个策略引用，前端显示 [降级目标]；空字符串=没有被引用，不显示</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FallbackTargetBadge *string `json:"FallbackTargetBadge,omitnil,omitempty" name:"FallbackTargetBadge"`
}

type KongServiceRoute struct {
	// <p>服务信息</p>
	Service *KongServicePreview `json:"Service,omitnil,omitempty" name:"Service"`

	// <p>路由总条数</p>
	RouteTotalCount *int64 `json:"RouteTotalCount,omitnil,omitempty" name:"RouteTotalCount"`

	// <p>是否有未返回的路由</p>
	RouteHasMore *bool `json:"RouteHasMore,omitnil,omitempty" name:"RouteHasMore"`

	// <p>路由信息</p>
	Routes []*KongRoutePreview `json:"Routes,omitnil,omitempty" name:"Routes"`
}

type KongServiceRouteList struct {
	// 路由列表。
	RouteList []*KongRoutePreview `json:"RouteList,omitnil,omitempty" name:"RouteList"`

	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type KongServiceWithRoutes struct {
	// <p>服务及路由列表</p>
	ServiceList []*KongServiceRoute `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`

	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type KongServices struct {
	// kong实例的服务列表
	ServiceList []*KongServicePreview `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`

	// 列表总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type KongTarget struct {
	// <p>Host</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>权重</p>
	Weight *int64 `json:"Weight,omitnil,omitempty" name:"Weight"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>Target 对应的 CVM 实例 ID。查询时由网关按 Target IP 在当前 VPC 反查得到；非 CVM 后端为空。</p>
	CvmInstanceId *string `json:"CvmInstanceId,omitnil,omitempty" name:"CvmInstanceId"`

	// <p>CVM实例名称</p>
	CvmInstanceName *string `json:"CvmInstanceName,omitnil,omitempty" name:"CvmInstanceName"`

	// <p>健康状态</p>
	Health *string `json:"Health,omitnil,omitempty" name:"Health"`

	// <p>Target ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>Target的来源</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>target标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`
}

type KongUpstreamInfo struct {
	// <p>IP或域名</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>服务来源 ID。可通过 DescribeNativeGatewayServiceSources（查询网关服务来源实例列表）获取，或在控制台查看。</p>
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务（注册中心或Kubernetes中的服务）名字</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>服务后端类型是IPList时提供</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Targets []*KongTarget `json:"Targets,omitnil,omitempty" name:"Targets"`

	// <p>服务来源类型</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>SCF函数类型</p>
	ScfType *string `json:"ScfType,omitnil,omitempty" name:"ScfType"`

	// <p>SCF函数命名空间</p>
	ScfNamespace *string `json:"ScfNamespace,omitnil,omitempty" name:"ScfNamespace"`

	// <p>SCF函数名</p>
	ScfLambdaName *string `json:"ScfLambdaName,omitnil,omitempty" name:"ScfLambdaName"`

	// <p>SCF函数版本</p>
	ScfLambdaQualifier *string `json:"ScfLambdaQualifier,omitnil,omitempty" name:"ScfLambdaQualifier"`

	// <p>冷启动时间，单位秒</p>
	SlowStart *int64 `json:"SlowStart,omitnil,omitempty" name:"SlowStart"`

	// <p>负载均衡算法，默认为 round-robin，还支持 least-connections、consistent-hashing</p>
	Algorithm *string `json:"Algorithm,omitnil,omitempty" name:"Algorithm"`

	// <p>一致性哈希依据。取值 ip、header、cookie。仅 Algorithm 为 consistent-hashing 时有效</p>
	HashOn *string `json:"HashOn,omitnil,omitempty" name:"HashOn"`

	// <p>HashOn 为 header 时的请求 Header 名称，字符为数字、大小写字母、下划线和连字符</p>
	HashOnHeader *string `json:"HashOnHeader,omitnil,omitempty" name:"HashOnHeader"`

	// <p>HashOn 为 cookie 时的 Cookie 名称，字符为数字、大小写字母、下划线和连字符</p>
	HashOnCookie *string `json:"HashOnCookie,omitnil,omitempty" name:"HashOnCookie"`

	// <p>HashOn 为 cookie 时的 Cookie 路径。不传时为 /，必须以 / 开头</p>
	HashOnCookiePath *string `json:"HashOnCookiePath,omitnil,omitempty" name:"HashOnCookiePath"`

	// <p>一致性哈希的槽位数，范围 10 到 2147483647。仅 Algorithm 为 consistent-hashing 时有效</p>
	Slots *int64 `json:"Slots,omitnil,omitempty" name:"Slots"`

	// <p>CVM 弹性伸缩组 ID，仅 UpstreamType 为 IPList 时有效。可通过弹性伸缩控制台或 DescribeAutoScalingGroups 获取，且伸缩组 VPC 须与网关 VPC 一致。</p>
	AutoScalingGroupID *string `json:"AutoScalingGroupID,omitnil,omitempty" name:"AutoScalingGroupID"`

	// <p>CVM弹性伸缩组端口</p>
	AutoScalingCvmPort *uint64 `json:"AutoScalingCvmPort,omitnil,omitempty" name:"AutoScalingCvmPort"`

	// <p>CVM弹性伸缩组使用的CVM TAT命令状态</p>
	AutoScalingTatCmdStatus *string `json:"AutoScalingTatCmdStatus,omitnil,omitempty" name:"AutoScalingTatCmdStatus"`

	// <p>CVM弹性伸缩组生命周期挂钩状态</p>
	AutoScalingHookStatus *string `json:"AutoScalingHookStatus,omitnil,omitempty" name:"AutoScalingHookStatus"`

	// <p>服务来源的名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>精确的服务来源类型，新建服务来源时候传入的类型</p>
	RealSourceType *string `json:"RealSourceType,omitnil,omitempty" name:"RealSourceType"`

	// <p>upstream健康状态HEALTHY（健康）, UNHEALTHY（异常）, HEALTHCHECKS_OFF（未开启）和NONE（不支持健康检查）</p>
	HealthStatus *string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>云函数是否开启CAM鉴权，不填时默认为开启(true)</p>
	ScfCamAuthEnable *bool `json:"ScfCamAuthEnable,omitnil,omitempty" name:"ScfCamAuthEnable"`

	// <p>云函数是否开启Base64编码，默认为false</p>
	ScfIsBase64Encoded *bool `json:"ScfIsBase64Encoded,omitnil,omitempty" name:"ScfIsBase64Encoded"`

	// <p>云函数是否开启响应集成，默认为false</p>
	ScfIsIntegratedResponse *bool `json:"ScfIsIntegratedResponse,omitnil,omitempty" name:"ScfIsIntegratedResponse"`
}

type KongUpstreamList struct {
	// 无
	UpstreamList []*KongUpstreamPreview `json:"UpstreamList,omitnil,omitempty" name:"UpstreamList"`
}

type KongUpstreamPreview struct {
	// 服务ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 服务名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 后端配置
	Target []*KongTarget `json:"Target,omitnil,omitempty" name:"Target"`
}

type KongUserTagKV struct {
	// <p>标签 ID</p>
	TagId *uint64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>标签 Key</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签 Value</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type Label struct {
	// 标签键名称
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 标签值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type LaneTrafficEntry struct {
	//    // type == "polarismesh.cn/gateway/tse-gateway, 则 selector 为 TSEGatewaySelector
	//    // type == "polarismesh.cn/gateway/spring-cloud-gateway", 则 selector 为 ServiceGatewaySelector
	//    // type == "polarismesh.cn/service, 则 selector 为 ServiceSelector
	// 注意：此字段可能返回 null，表示取不到有效值。
	EntryType *string `json:"EntryType,omitnil,omitempty" name:"EntryType"`

	// TSE云原生网关选择器
	// 注意：此字段可能返回 null，表示取不到有效值。
	TSEGatewaySelector *TSEGatewaySelector `json:"TSEGatewaySelector,omitnil,omitempty" name:"TSEGatewaySelector"`

	// 微服务网关选择器
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceGatewaySelector *ServiceGatewaySelector `json:"ServiceGatewaySelector,omitnil,omitempty" name:"ServiceGatewaySelector"`

	// 普通微服务选择器
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceSelector *ServiceSelector `json:"ServiceSelector,omitnil,omitempty" name:"ServiceSelector"`
}

type LimitRule struct {
	// 精确限流阈值
	AccurateQpsThresholds []*AccurateQpsThreshold `json:"AccurateQpsThresholds,omitnil,omitempty" name:"AccurateQpsThresholds"`

	// 请求匹配条件
	Filters []*RuleFilter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// 参数限流依据组合
	LimitBy []*KeyValue `json:"LimitBy,omitnil,omitempty" name:"LimitBy"`

	// 限流阈值
	QpsThresholds []*QpsThreshold `json:"QpsThresholds,omitnil,omitempty" name:"QpsThresholds"`

	// 是否启用该条参数限流规则。不传或 true 表示启用；false 表示禁用，配置保留但不对流量生效。与 LimitDetail.Enabled（整个限流插件开关）相互独立。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`
}

type ListCloudNativeAPIGatewayLLMModelAPI struct {
	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// AI 网关模型 API 列表。
	DataList []*CloudNativeAPIGatewayLLMModelAPI `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type ListCloudNativeAPIGatewayLLMModelService struct {
	// 模型服务数量。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 模型服务列表。
	DataList []*CloudNativeAPIGatewayLLMModelService `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type ListCloudNativeAPIGatewayResult struct {
	// 总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 云原生API网关实例列表。
	GatewayList []*DescribeCloudNativeAPIGatewayResult `json:"GatewayList,omitnil,omitempty" name:"GatewayList"`
}

type ListCloudNativeAPIGatewayStrategyBindingGroupInfoResult struct {
	// 数量
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 云原生API网关实例策略绑定网关分组列表
	GroupInfos []*CloudNativeAPIGatewayStrategyBindingGroupInfo `json:"GroupInfos,omitnil,omitempty" name:"GroupInfos"`
}

type ListCloudNativeAPIGatewayStrategyResult struct {
	// 总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 云原生API网关实例策略列表。
	StrategyList []*CloudNativeAPIGatewayStrategy `json:"StrategyList,omitnil,omitempty" name:"StrategyList"`
}

type ListFilter struct {
	// 过滤字段
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 过滤值
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type Location struct {
	// 大区
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// 可用区
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 机房
	Campus *string `json:"Campus,omitnil,omitempty" name:"Campus"`
}

type MaintenanceWindow struct {
	// <p>时区</p>
	TimeZone *string `json:"TimeZone,omitnil,omitempty" name:"TimeZone"`

	// <p>星期</p>
	DayOfWeek *int64 `json:"DayOfWeek,omitnil,omitempty" name:"DayOfWeek"`

	// <p>开始时间</p><p>参数格式：hh:mm</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>结束时间</p><p>参数格式：hh:mm</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`
}

type Metadata struct {
	// 元数据键名。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 元数据键值。不填则默认为空字符串。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

// Predefined struct for user
type ModifyAIGWCustomGuardrailPolicyRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>策略名称，长度 1～64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>策略描述，最长 200；传空字符串可清空</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用策略</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>审核服务局部更新配置</p>
	ServiceConfig *CustomGuardrailServiceConfigPatch `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核服务鉴权局部更新配置</p>
	AuthConfig *CustomGuardrailAuthConfigPatch `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>审核响应判定局部更新配置</p>
	DecisionConfig *CustomGuardrailDecisionConfigPatch `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>处理行为局部更新配置</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigPatch `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>过滤与采样局部更新配置</p>
	FilterConfig *CustomGuardrailFilterConfigPatch `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>资源绑定范围，global 或 resource。修改时传入的是新的完整范围，不是增量追加。</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`
}

type ModifyAIGWCustomGuardrailPolicyRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>策略 ID</p>
	PolicyId *string `json:"PolicyId,omitnil,omitempty" name:"PolicyId"`

	// <p>策略名称，长度 1～64</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>策略描述，最长 200；传空字符串可清空</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用策略</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>审核服务局部更新配置</p>
	ServiceConfig *CustomGuardrailServiceConfigPatch `json:"ServiceConfig,omitnil,omitempty" name:"ServiceConfig"`

	// <p>审核服务鉴权局部更新配置</p>
	AuthConfig *CustomGuardrailAuthConfigPatch `json:"AuthConfig,omitnil,omitempty" name:"AuthConfig"`

	// <p>审核响应判定局部更新配置</p>
	DecisionConfig *CustomGuardrailDecisionConfigPatch `json:"DecisionConfig,omitnil,omitempty" name:"DecisionConfig"`

	// <p>处理行为局部更新配置</p>
	BehaviorConfig *CustomGuardrailBehaviorConfigPatch `json:"BehaviorConfig,omitnil,omitempty" name:"BehaviorConfig"`

	// <p>过滤与采样局部更新配置</p>
	FilterConfig *CustomGuardrailFilterConfigPatch `json:"FilterConfig,omitnil,omitempty" name:"FilterConfig"`

	// <p>资源绑定范围，global 或 resource。修改时传入的是新的完整范围，不是增量追加。</p>
	Scope *CustomGuardrailScopeInput `json:"Scope,omitnil,omitempty" name:"Scope"`
}

func (r *ModifyAIGWCustomGuardrailPolicyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWCustomGuardrailPolicyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "PolicyId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "Enabled")
	delete(f, "ServiceConfig")
	delete(f, "AuthConfig")
	delete(f, "DecisionConfig")
	delete(f, "BehaviorConfig")
	delete(f, "FilterConfig")
	delete(f, "Scope")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWCustomGuardrailPolicyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWCustomGuardrailPolicyResponseParams struct {
	// <p>接口业务结果，位于完整云 API 响应 Response.Result。存在 Success 时仍须单独判断；Response.RequestId 是本次云 API 请求标识。</p>
	Result *ModifyAIGWCustomGuardrailPolicyResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWCustomGuardrailPolicyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWCustomGuardrailPolicyResponseParams `json:"Response"`
}

func (r *ModifyAIGWCustomGuardrailPolicyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWCustomGuardrailPolicyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type ModifyAIGWCustomGuardrailPolicyResult struct {
	// <p>本次配置同步是否全部成功。即使云 API 未返回 Response.Error，仍须检查此值、SyncStatus 和 FailedResources。</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>变更后的策略</p>
	Policy *CustomGuardrailPolicy `json:"Policy,omitnil,omitempty" name:"Policy"`

	// <p>本次同步成功的业务资源引用；Modify 返回的不是严格的新增差集。</p>
	AddedResources []*CustomGuardrailResourceRef `json:"AddedResources,omitnil,omitempty" name:"AddedResources"`

	// <p>与修改前相比移除的 Route 绑定数量；一个业务资源可有多条 Route，因此不等于业务资源数量。</p>
	RemovedCount *int64 `json:"RemovedCount,omitnil,omitempty" name:"RemovedCount"`

	// <p>失败资源及原因；非空表示配置同步仍需处理，不要因 HTTP 200 判定全部成功。</p>
	FailedResources []*CustomGuardrailSyncFailure `json:"FailedResources,omitnil,omitempty" name:"FailedResources"`

	// <p>同步状态：pending 待同步，synced 已完成本次配置同步，partial 部分失败，failed 失败。需结合 FailedResources/SyncError；synced 不等于已完成所有数据面实例的业务端到端验证。</p>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`
}

// Predefined struct for user
type ModifyAutoScalerResourceStrategyRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标伸缩配置
	Config *CloudNativeAPIGatewayStrategyAutoScalerConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 定时伸缩配置
	//
	// Deprecated: CronScalerConfig is deprecated.
	CronScalerConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronScalerConfig,omitnil,omitempty" name:"CronScalerConfig"`

	// 最大节点数
	//
	// Deprecated: MaxReplicas is deprecated.
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 指标伸缩配置
	CronConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronConfig,omitnil,omitempty" name:"CronConfig"`
}

type ModifyAutoScalerResourceStrategyRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 策略名称
	StrategyName *string `json:"StrategyName,omitnil,omitempty" name:"StrategyName"`

	// 策略描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 指标伸缩配置
	Config *CloudNativeAPIGatewayStrategyAutoScalerConfig `json:"Config,omitnil,omitempty" name:"Config"`

	// 定时伸缩配置
	CronScalerConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronScalerConfig,omitnil,omitempty" name:"CronScalerConfig"`

	// 最大节点数
	MaxReplicas *int64 `json:"MaxReplicas,omitnil,omitempty" name:"MaxReplicas"`

	// 指标伸缩配置
	CronConfig *CloudNativeAPIGatewayStrategyCronScalerConfig `json:"CronConfig,omitnil,omitempty" name:"CronConfig"`
}

func (r *ModifyAutoScalerResourceStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoScalerResourceStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	delete(f, "StrategyName")
	delete(f, "Description")
	delete(f, "Config")
	delete(f, "CronScalerConfig")
	delete(f, "MaxReplicas")
	delete(f, "CronConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAutoScalerResourceStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAutoScalerResourceStrategyResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAutoScalerResourceStrategyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAutoScalerResourceStrategyResponseParams `json:"Response"`
}

func (r *ModifyAutoScalerResourceStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAutoScalerResourceStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayCanaryRuleRequestParams struct {
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 优先级，同一个服务的灰度规则优先级是唯一的
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 灰度规则配置
	CanaryRule *CloudNativeAPIGatewayCanaryRule `json:"CanaryRule,omitnil,omitempty" name:"CanaryRule"`

	// 灰度规则配置列表，如果配置了此参数，将以此参数为准，忽略Priority和CanaryRule参数
	CanaryRuleList []*CanaryPriorityRule `json:"CanaryRuleList,omitnil,omitempty" name:"CanaryRuleList"`
}

type ModifyCloudNativeAPIGatewayCanaryRuleRequest struct {
	*tchttp.BaseRequest
	
	// 网关 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务 ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// 优先级，同一个服务的灰度规则优先级是唯一的
	Priority *int64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// 灰度规则配置
	CanaryRule *CloudNativeAPIGatewayCanaryRule `json:"CanaryRule,omitnil,omitempty" name:"CanaryRule"`

	// 灰度规则配置列表，如果配置了此参数，将以此参数为准，忽略Priority和CanaryRule参数
	CanaryRuleList []*CanaryPriorityRule `json:"CanaryRuleList,omitnil,omitempty" name:"CanaryRuleList"`
}

func (r *ModifyCloudNativeAPIGatewayCanaryRuleRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayCanaryRuleRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceId")
	delete(f, "Priority")
	delete(f, "CanaryRule")
	delete(f, "CanaryRuleList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayCanaryRuleRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayCanaryRuleResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayCanaryRuleResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayCanaryRuleResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayCanaryRuleResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayCanaryRuleResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayCertificateRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 证书名称，即将废弃
	//
	// Deprecated: Name is deprecated.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 证书私钥，CertSource为native时必填。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 证书pem格式，CertSource为native时必填。
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// 绑定的域名，即将废弃
	//
	// Deprecated: BindDomains is deprecated.
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// ssl平台证书 Id，CertSource为ssl时必填。
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// 证书来源
	// - ssl (ssl平台证书)，默认值
	// - native (kong自定义证书) 
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`
}

type ModifyCloudNativeAPIGatewayCertificateRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 证书名称，即将废弃
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 证书私钥，CertSource为native时必填。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 证书pem格式，CertSource为native时必填。
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// 绑定的域名，即将废弃
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// ssl平台证书 Id，CertSource为ssl时必填。
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// 证书来源
	// - ssl (ssl平台证书)，默认值
	// - native (kong自定义证书) 
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`
}

func (r *ModifyCloudNativeAPIGatewayCertificateRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayCertificateRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "Name")
	delete(f, "Key")
	delete(f, "Crt")
	delete(f, "BindDomains")
	delete(f, "CertId")
	delete(f, "CertSource")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayCertificateRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayCertificateResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayCertificateResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayCertificateResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayCertificateResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayCertificateResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerGroupRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者组名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>启用状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>消费者组描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者组名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>启用状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>消费者组描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "Name")
	delete(f, "Status")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayConsumerGroupResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者 ID。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>消费者名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级，默认Medium</p><p>枚举值：</p><ul><li>Low： 低优先级</li><li>Medium： 中优先级</li><li>High： 高优先级</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>消费者描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者 ID。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>消费者名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>优先级，默认Medium</p><p>枚举值：</p><ul><li>Low： 低优先级</li><li>Medium： 中优先级</li><li>High： 高优先级</li></ul>
	Priority *string `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>消费者描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerId")
	delete(f, "Name")
	delete(f, "Priority")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayConsumerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayConsumerResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelAPIRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识。</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>模型 API 名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>统一前缀路径（可选）。例如 /v1/openai。</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>模型 API 描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>关联的模型服务 ID 列表，长度 1-10。修改模型服务路由时，须同时传入非空的 ListModelServiceId 和 ModelServiceRoute，两个字段也可同时省略。</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>多模型服务路由策略。AUTO 智能压缩通过 AutoRouteConfig.CompressionEnabled 控制；修改路由为整体替换，不传此开关视为关闭智能压缩。修改模型服务路由时，须同时传入 ModelServiceRoute 和非空的 ListModelServiceId，两个字段也可同时省略。</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header 路由匹配规则。当前仅支持 Operator=exact。</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>按请求体顶层 model 字段匹配模型 API 的全量最终态配置。要保留现值必须提交完整对象；省略或 null 表示清空。</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>是否启用跨服务 Fallback。</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>跨服务 Fallback 配置。EnableCrossServiceFallback=true 时必填。</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>标签过滤策略。需要网关版本 ≥ 3.9.4。</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>日志输出配置。需要网关版本 ≥ 3.9.4。</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>AI 网关Rerank场景最大文档数限制配置</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// 敏感信息路由配置。PolicyIds 可选择已启用且生效范围覆盖本模型 API 的内容安全策略，最多 10 个，不得重复。
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>请求优先级配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>单模型 API 的顶层标准模型名称。不传保留原值，传空字符串清空，传非空字符串设置新值；仅单模型场景可设置。已配置顶层标准模型名时，需先清空该字段再切换多模型路由。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type ModifyCloudNativeAPIGatewayLLMModelAPIRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识。</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>模型 API 名称，最长 60 字符。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>统一前缀路径（可选）。例如 /v1/openai。</p>
	BasePath *string `json:"BasePath,omitnil,omitempty" name:"BasePath"`

	// <p>模型 API 描述。最长 200 字符。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>关联的模型服务 ID 列表，长度 1-10。修改模型服务路由时，须同时传入非空的 ListModelServiceId 和 ModelServiceRoute，两个字段也可同时省略。</p>
	ListModelServiceId []*string `json:"ListModelServiceId,omitnil,omitempty" name:"ListModelServiceId"`

	// <p>多模型服务路由策略。AUTO 智能压缩通过 AutoRouteConfig.CompressionEnabled 控制；修改路由为整体替换，不传此开关视为关闭智能压缩。修改模型服务路由时，须同时传入 ModelServiceRoute 和非空的 ListModelServiceId，两个字段也可同时省略。</p>
	ModelServiceRoute *CloudNativeAPIGatewayLLMModelServiceRoute `json:"ModelServiceRoute,omitnil,omitempty" name:"ModelServiceRoute"`

	// <p>Header 路由匹配规则。当前仅支持 Operator=exact。</p>
	MatchHeaders []*AIGWKVMatch `json:"MatchHeaders,omitnil,omitempty" name:"MatchHeaders"`

	// <p>按请求体顶层 model 字段匹配模型 API 的全量最终态配置。要保留现值必须提交完整对象；省略或 null 表示清空。</p>
	ModelNameRoute *AIGWModelNameRoute `json:"ModelNameRoute,omitnil,omitempty" name:"ModelNameRoute"`

	// <p>是否启用跨服务 Fallback。</p>
	EnableCrossServiceFallback *bool `json:"EnableCrossServiceFallback,omitnil,omitempty" name:"EnableCrossServiceFallback"`

	// <p>跨服务 Fallback 配置。EnableCrossServiceFallback=true 时必填。</p>
	CrossServiceFallbackConfig *AIGWCrossServiceFallbackConfig `json:"CrossServiceFallbackConfig,omitnil,omitempty" name:"CrossServiceFallbackConfig"`

	// <p>标签过滤策略。需要网关版本 ≥ 3.9.4。</p>
	TagFilter *AIGWTagFilter `json:"TagFilter,omitnil,omitempty" name:"TagFilter"`

	// <p>日志输出配置。需要网关版本 ≥ 3.9.4。</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>AI 网关Rerank场景最大文档数限制配置</p>
	MaxDocumentsConfig *AIGWRerankMaxDocumentsConfig `json:"MaxDocumentsConfig,omitnil,omitempty" name:"MaxDocumentsConfig"`

	// 敏感信息路由配置。PolicyIds 可选择已启用且生效范围覆盖本模型 API 的内容安全策略，最多 10 个，不得重复。
	SensitiveWordRoute *AIGWSensitiveWordRoute `json:"SensitiveWordRoute,omitnil,omitempty" name:"SensitiveWordRoute"`

	// <p>请求优先级配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>单模型 API 的顶层标准模型名称。不传保留原值，传空字符串清空，传非空字符串设置新值；仅单模型场景可设置。已配置顶层标准模型名时，需先清空该字段再切换多模型路由。仅对应 TIONE 模型服务时可配置。非空值最长 256 字节，支持中文、英文、数字、下划线和短横线，须以中文、英文或数字开头。同一网关内不同模型 API 不得使用相同的标准模型名称；同一模型 API 内同一模型服务在多处配置时须保持一致。</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelAPIRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "Name")
	delete(f, "BasePath")
	delete(f, "Description")
	delete(f, "ListModelServiceId")
	delete(f, "ModelServiceRoute")
	delete(f, "MatchHeaders")
	delete(f, "ModelNameRoute")
	delete(f, "EnableCrossServiceFallback")
	delete(f, "CrossServiceFallbackConfig")
	delete(f, "TagFilter")
	delete(f, "LogConfig")
	delete(f, "MaxDocumentsConfig")
	delete(f, "SensitiveWordRoute")
	delete(f, "PriorityScheduleConfig")
	delete(f, "StandardModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelAPIRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams struct {
	// <p>是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelAPIResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelAPIResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelAPIResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelAPIResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelServiceRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型服务 ID，全局唯一标识。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>修改服务名称，长度2-50字符，支持中英文、数字、下划线。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改默认模型，模型选择方式为 Specify 时必填。</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>修改模型选择方式，选项：Specify（指定模型）、PassThrough（透传请求模型）。</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>修改开启模型降级，模型选择方式为 Specify 时必填。</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>修改可以配置备用模型规则，EnableSpecifyModelFallback 为 true 时必填。</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>修改开启模型参数校验，是否校验客户端传递的 model 参数, 模型选择方式为 PassThrough 时必填</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>修改模型检验信息，EnableModelParamCheck 为 true 时必填。</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>修改描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>修改模型服务地址</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>连接超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数</p><p>取值范围：[0, 5]</p><p>单位：次</p><p>默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式</p><p>枚举值：</p><ul><li>FixedPath： 固定路径</li><li>AutoConcat： 自动拼接</li></ul>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>模型改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>来源 id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务名字</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>扩展参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>密钥轮转开关</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>密钥轮转天数</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>外部服务来源ID</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>自定义供应商名称</p><p>仅当Provider值为&quot;custom&quot;时允许填写</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`
}

type ModifyCloudNativeAPIGatewayLLMModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型服务 ID，全局唯一标识。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>修改服务名称，长度2-50字符，支持中英文、数字、下划线。</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>修改默认模型，模型选择方式为 Specify 时必填。</p>
	DefaultModel *string `json:"DefaultModel,omitnil,omitempty" name:"DefaultModel"`

	// <p>修改模型选择方式，选项：Specify（指定模型）、PassThrough（透传请求模型）。</p>
	ModelSelector *string `json:"ModelSelector,omitnil,omitempty" name:"ModelSelector"`

	// <p>修改开启模型降级，模型选择方式为 Specify 时必填。</p>
	EnableModelFallback *bool `json:"EnableModelFallback,omitnil,omitempty" name:"EnableModelFallback"`

	// <p>修改可以配置备用模型规则，EnableSpecifyModelFallback 为 true 时必填。</p>
	ModelFallbackRule *CloudNativeAPIGatewayLLMModelFallbackRule `json:"ModelFallbackRule,omitnil,omitempty" name:"ModelFallbackRule"`

	// <p>修改开启模型参数校验，是否校验客户端传递的 model 参数, 模型选择方式为 PassThrough 时必填</p>
	EnableModelParamCheck *bool `json:"EnableModelParamCheck,omitnil,omitempty" name:"EnableModelParamCheck"`

	// <p>修改模型检验信息，EnableModelParamCheck 为 true 时必填。</p>
	ModelParamCheckRule *CloudNativeAPIGatewayLLMModelParamCheckInfo `json:"ModelParamCheckRule,omitnil,omitempty" name:"ModelParamCheckRule"`

	// <p>修改描述。</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>修改模型服务地址</p>
	UpstreamURL *string `json:"UpstreamURL,omitnil,omitempty" name:"UpstreamURL"`

	// <p>连接超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间</p><p>取值范围：[1, 3600000]</p><p>单位：毫秒</p><p>默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数</p><p>取值范围：[0, 5]</p><p>单位：次</p><p>默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式</p><p>枚举值：</p><ul><li>FixedPath： 固定路径</li><li>AutoConcat： 自动拼接</li></ul>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>模型改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

	// <p>来源 id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务名字</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>协议</p>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>扩展参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>密钥轮转开关</p>
	KeyRotationEnabled *bool `json:"KeyRotationEnabled,omitnil,omitempty" name:"KeyRotationEnabled"`

	// <p>密钥轮转天数</p>
	KeyRotationPeriodDays *uint64 `json:"KeyRotationPeriodDays,omitnil,omitempty" name:"KeyRotationPeriodDays"`

	// <p>外部服务来源ID</p>
	ExternalInstanceId *string `json:"ExternalInstanceId,omitnil,omitempty" name:"ExternalInstanceId"`

	// <p>自定义供应商名称</p><p>仅当Provider值为&quot;custom&quot;时允许填写</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceId")
	delete(f, "Name")
	delete(f, "DefaultModel")
	delete(f, "ModelSelector")
	delete(f, "EnableModelFallback")
	delete(f, "ModelFallbackRule")
	delete(f, "EnableModelParamCheck")
	delete(f, "ModelParamCheckRule")
	delete(f, "Description")
	delete(f, "UpstreamURL")
	delete(f, "ConnectTimeout")
	delete(f, "WriteTimeout")
	delete(f, "ReadTimeout")
	delete(f, "Retries")
	delete(f, "UpstreamUrlMode")
	delete(f, "SNI")
	delete(f, "QuotaLimit")
	delete(f, "Tags")
	delete(f, "ModelRewriteRules")
	delete(f, "SourceId")
	delete(f, "Namespace")
	delete(f, "ServiceName")
	delete(f, "Protocol")
	delete(f, "ExtParams")
	delete(f, "KeyRotationEnabled")
	delete(f, "KeyRotationPeriodDays")
	delete(f, "ExternalInstanceId")
	delete(f, "CustomProviderName")
	delete(f, "LoadBalanceConfig")
	delete(f, "LengthLimitConfig")
	delete(f, "SmartBalance")
	delete(f, "CustomProviderId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelServiceResponseParams struct {
	// <p>是否成功</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelServiceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否开启 CLS 日志。暂时取值只能是 true，即只能从关闭状态变成开启状态。
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// 公网计费模式。可选取值 BANDWIDTH | TRAFFIC ，表示按带宽和按流量计费。
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// 是否开启实例删除保护,默认false
	DeleteProtect *bool `json:"DeleteProtect,omitnil,omitempty" name:"DeleteProtect"`
}

type ModifyCloudNativeAPIGatewayRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否开启 CLS 日志。暂时取值只能是 true，即只能从关闭状态变成开启状态。
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// 公网计费模式。可选取值 BANDWIDTH | TRAFFIC ，表示按带宽和按流量计费。
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// 是否开启实例删除保护,默认false
	DeleteProtect *bool `json:"DeleteProtect,omitnil,omitempty" name:"DeleteProtect"`
}

func (r *ModifyCloudNativeAPIGatewayRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Description")
	delete(f, "EnableCls")
	delete(f, "InternetPayMode")
	delete(f, "DeleteProtect")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRouteRateLimitRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

type ModifyCloudNativeAPIGatewayRouteRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由id，或路由名称。
	// 不支持“未命名”
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

func (r *ModifyCloudNativeAPIGatewayRouteRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayRouteRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "LimitDetail")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayRouteRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRouteRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayRouteRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayRouteRateLimitResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayRouteRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayRouteRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRouteRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>所属服务的ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>路由的ID，实例级别唯一</p>
	RouteID *string `json:"RouteID,omitnil,omitempty" name:"RouteID"`

	// <p>路由的名字，实例级别唯一，可以不提供</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>路由的方法，其中方法可选值：</p><ul><li>GET</li><li>POST</li><li>DELETE</li><li>PUT</li><li>OPTIONS</li><li>PATCH</li><li>HEAD</li><li>ANY</li><li>TRACE</li><li>COPY</li><li>MOVE</li><li>PROPFIND</li><li>PROPPATCH</li><li>MKCOL</li><li>LOCK</li><li>UNLOCK</li></ul>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由的域名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>路由的路径</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>路由的协议，可选</p><ul><li>https</li><li>http</li></ul>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>转发到后端时是否保留Host</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>https重定向状态码</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>转发到后端时是否StripPath</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>是否开启强制HTTPS</p>
	//
	// Deprecated: ForceHttps is deprecated.
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>四层匹配的目的端口</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>路由的Headers</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>是否缓存请求body，默认true</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>是否缓存响应body，默认true</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>增加优先级</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>querysring参数</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>路由级超时时间，单位ms</p>
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

type ModifyCloudNativeAPIGatewayRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>所属服务的ID</p>
	ServiceID *string `json:"ServiceID,omitnil,omitempty" name:"ServiceID"`

	// <p>路由的ID，实例级别唯一</p>
	RouteID *string `json:"RouteID,omitnil,omitempty" name:"RouteID"`

	// <p>路由的名字，实例级别唯一，可以不提供</p>
	RouteName *string `json:"RouteName,omitnil,omitempty" name:"RouteName"`

	// <p>路由的方法，其中方法可选值：</p><ul><li>GET</li><li>POST</li><li>DELETE</li><li>PUT</li><li>OPTIONS</li><li>PATCH</li><li>HEAD</li><li>ANY</li><li>TRACE</li><li>COPY</li><li>MOVE</li><li>PROPFIND</li><li>PROPPATCH</li><li>MKCOL</li><li>LOCK</li><li>UNLOCK</li></ul>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由的域名</p>
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>路由的路径</p>
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>路由的协议，可选</p><ul><li>https</li><li>http</li></ul>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>转发到后端时是否保留Host</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>https重定向状态码</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>转发到后端时是否StripPath</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>是否开启强制HTTPS</p>
	ForceHttps *bool `json:"ForceHttps,omitnil,omitempty" name:"ForceHttps"`

	// <p>四层匹配的目的端口</p>
	DestinationPorts []*uint64 `json:"DestinationPorts,omitnil,omitempty" name:"DestinationPorts"`

	// <p>路由的Headers</p>
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// <p>是否缓存请求body，默认true</p>
	RequestBuffering *bool `json:"RequestBuffering,omitnil,omitempty" name:"RequestBuffering"`

	// <p>是否缓存响应body，默认true</p>
	ResponseBuffering *bool `json:"ResponseBuffering,omitnil,omitempty" name:"ResponseBuffering"`

	// <p>增加优先级</p>
	RegexPriority *int64 `json:"RegexPriority,omitnil,omitempty" name:"RegexPriority"`

	// <p>querysring参数</p>
	QueryStringParameters []*KVMapping `json:"QueryStringParameters,omitnil,omitempty" name:"QueryStringParameters"`

	// <p>路由级超时时间，单位ms</p>
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`
}

func (r *ModifyCloudNativeAPIGatewayRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceID")
	delete(f, "RouteID")
	delete(f, "RouteName")
	delete(f, "Methods")
	delete(f, "Hosts")
	delete(f, "Paths")
	delete(f, "Protocols")
	delete(f, "PreserveHost")
	delete(f, "HttpsRedirectStatusCode")
	delete(f, "StripPath")
	delete(f, "ForceHttps")
	delete(f, "DestinationPorts")
	delete(f, "Headers")
	delete(f, "RequestBuffering")
	delete(f, "ResponseBuffering")
	delete(f, "RegexPriority")
	delete(f, "QueryStringParameters")
	delete(f, "Timeout")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRouteResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayRouteResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayRouteResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewaySecretKeyStatusRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥 ID（以 secret- 开头）。</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>密钥状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCloudNativeAPIGatewaySecretKeyStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>密钥 ID（以 secret- 开头）。</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// <p>密钥状态。</p><p>枚举值：</p><ul><li>Enable：启用</li><li>Disable：禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SecretKeyId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewaySecretKeyStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewaySecretKeyStatusResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewaySecretKeyStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewaySecretKeyStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayServiceRateLimitRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

type ModifyCloudNativeAPIGatewayServiceRateLimitRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称，或服务ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 限流配置
	LimitDetail *CloudNativeAPIGatewayRateLimitDetail `json:"LimitDetail,omitnil,omitempty" name:"LimitDetail"`
}

func (r *ModifyCloudNativeAPIGatewayServiceRateLimitRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayServiceRateLimitRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "LimitDetail")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayServiceRateLimitRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayServiceRateLimitResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayServiceRateLimitResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayServiceRateLimitResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayServiceRateLimitResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayServiceRateLimitResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayServiceRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 请求协议： 
	// - https 
	// - http 
	// - tcp 
	// - udp
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 超时时间，单位ms
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 重试次数
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 服务类型: 
	// - Kubernetes 
	// - Registry
	// - IPList
	// - HostIP
	// - Scf	
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 服务配置
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 服务ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

type ModifyCloudNativeAPIGatewayServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 请求协议： 
	// - https 
	// - http 
	// - tcp 
	// - udp
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// 超时时间，单位ms
	Timeout *int64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// 重试次数
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// 服务类型: 
	// - Kubernetes 
	// - Registry
	// - IPList
	// - HostIP
	// - Scf	
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// 服务配置
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// 服务ID
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// 请求路径
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`
}

func (r *ModifyCloudNativeAPIGatewayServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Protocol")
	delete(f, "Timeout")
	delete(f, "Retries")
	delete(f, "UpstreamType")
	delete(f, "UpstreamInfo")
	delete(f, "ID")
	delete(f, "Path")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayServiceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayServiceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayServiceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayServiceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigFileGroupRequestParams struct {
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件组
	ConfigFileGroup *ConfigFileGroup `json:"ConfigFileGroup,omitnil,omitempty" name:"ConfigFileGroup"`
}

type ModifyConfigFileGroupRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件组
	ConfigFileGroup *ConfigFileGroup `json:"ConfigFileGroup,omitnil,omitempty" name:"ConfigFileGroup"`
}

func (r *ModifyConfigFileGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigFileGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFileGroup")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConfigFileGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigFileGroupResponseParams struct {
	// 修改是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConfigFileGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConfigFileGroupResponseParams `json:"Response"`
}

func (r *ModifyConfigFileGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigFileGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigFilesRequestParams struct {
	// ins-df344df5	
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表
	ConfigFile *ConfigFile `json:"ConfigFile,omitnil,omitempty" name:"ConfigFile"`
}

type ModifyConfigFilesRequest struct {
	*tchttp.BaseRequest
	
	// ins-df344df5	
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件列表
	ConfigFile *ConfigFile `json:"ConfigFile,omitnil,omitempty" name:"ConfigFile"`
}

func (r *ModifyConfigFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFile")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConfigFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConfigFilesResponseParams struct {
	// 修改是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConfigFilesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConfigFilesResponseParams `json:"Response"`
}

func (r *ModifyConfigFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConfigFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleNetworkRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网络类型：
	// - Open 公网
	// - Internal 内网（暂不支持）
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// 开启Konga网络，不填时默认为Open
	// - Open，开启
	// - Close，关闭
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 访问控制策略
	AccessControl *NetworkAccessControl `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`
}

type ModifyConsoleNetworkRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网络类型：
	// - Open 公网
	// - Internal 内网（暂不支持）
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// 开启Konga网络，不填时默认为Open
	// - Open，开启
	// - Close，关闭
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// 访问控制策略
	AccessControl *NetworkAccessControl `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`
}

func (r *ModifyConsoleNetworkRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleNetworkRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "NetworkType")
	delete(f, "Operate")
	delete(f, "AccessControl")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyConsoleNetworkRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyConsoleNetworkResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyConsoleNetworkResponse struct {
	*tchttp.BaseResponse
	Response *ModifyConsoleNetworkResponseParams `json:"Response"`
}

func (r *ModifyConsoleNetworkResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyConsoleNetworkResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceAliasRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名所指向的服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

type ModifyGovernanceAliasRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务别名
	Alias *string `json:"Alias,omitnil,omitempty" name:"Alias"`

	// 服务别名命名空间
	AliasNamespace *string `json:"AliasNamespace,omitnil,omitempty" name:"AliasNamespace"`

	// 服务别名所指向的服务名
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 服务别名所指向的命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务别名描述
	Comment *string `json:"Comment,omitnil,omitempty" name:"Comment"`
}

func (r *ModifyGovernanceAliasRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceAliasRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "Alias")
	delete(f, "AliasNamespace")
	delete(f, "Service")
	delete(f, "Namespace")
	delete(f, "Comment")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGovernanceAliasRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceAliasResponseParams struct {
	// 创建是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGovernanceAliasResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGovernanceAliasResponseParams `json:"Response"`
}

func (r *ModifyGovernanceAliasResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceAliasResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceInstancesRequestParams struct {
	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务实例信息。</p>
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

type ModifyGovernanceInstancesRequest struct {
	*tchttp.BaseRequest
	
	// <p>tse实例id。</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>服务实例信息。</p>
	GovernanceInstances []*GovernanceInstanceUpdate `json:"GovernanceInstances,omitnil,omitempty" name:"GovernanceInstances"`
}

func (r *ModifyGovernanceInstancesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceInstancesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceInstances")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGovernanceInstancesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceInstancesResponseParams struct {
	// <p>修改是否成功。</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGovernanceInstancesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGovernanceInstancesResponseParams `json:"Response"`
}

func (r *ModifyGovernanceInstancesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceInstancesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceLaneGroupsRequestParams struct {
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*GovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

type ModifyGovernanceLaneGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 引擎实例ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 泳道组规则列表
	LaneGroups []*GovernanceLaneGroup `json:"LaneGroups,omitnil,omitempty" name:"LaneGroups"`
}

func (r *ModifyGovernanceLaneGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceLaneGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "LaneGroups")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGovernanceLaneGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceLaneGroupsResponseParams struct {
	// 是否创建成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGovernanceLaneGroupsResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGovernanceLaneGroupsResponseParams `json:"Response"`
}

func (r *ModifyGovernanceLaneGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceLaneGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceNamespacesRequestParams struct {
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

type ModifyGovernanceNamespacesRequest struct {
	*tchttp.BaseRequest
	
	// tse实例id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 命名空间信息。
	GovernanceNamespaces []*GovernanceNamespaceInput `json:"GovernanceNamespaces,omitnil,omitempty" name:"GovernanceNamespaces"`
}

func (r *ModifyGovernanceNamespacesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceNamespacesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceNamespaces")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGovernanceNamespacesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceNamespacesResponseParams struct {
	// 操作是否成功。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGovernanceNamespacesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGovernanceNamespacesResponseParams `json:"Response"`
}

func (r *ModifyGovernanceNamespacesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceNamespacesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceServicesRequestParams struct {
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

type ModifyGovernanceServicesRequest struct {
	*tchttp.BaseRequest
	
	// tse 实例 id。
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 服务信息。
	GovernanceServices []*GovernanceServiceInput `json:"GovernanceServices,omitnil,omitempty" name:"GovernanceServices"`
}

func (r *ModifyGovernanceServicesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceServicesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "GovernanceServices")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyGovernanceServicesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyGovernanceServicesResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyGovernanceServicesResponse struct {
	*tchttp.BaseResponse
	Response *ModifyGovernanceServicesResponseParams `json:"Response"`
}

func (r *ModifyGovernanceServicesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyGovernanceServicesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNativeGatewayServerGroupRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组 id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyNativeGatewayServerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组 id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyNativeGatewayServerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNativeGatewayServerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "Name")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNativeGatewayServerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNativeGatewayServerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNativeGatewayServerGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNativeGatewayServerGroupResponseParams `json:"Response"`
}

func (r *ModifyNativeGatewayServerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNativeGatewayServerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNativeGatewayServiceSourceRequestParams struct {
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源实例ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源名称
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 服务来源实例额外信息
	SourceInfo *SourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

type ModifyNativeGatewayServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源实例ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源名称
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 服务来源实例额外信息
	SourceInfo *SourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

func (r *ModifyNativeGatewayServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNativeGatewayServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayID")
	delete(f, "SourceID")
	delete(f, "SourceName")
	delete(f, "SourceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNativeGatewayServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNativeGatewayServiceSourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNativeGatewayServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNativeGatewayServiceSourceResponseParams `json:"Response"`
}

func (r *ModifyNativeGatewayServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNativeGatewayServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkAccessStrategyRequestParams struct {
	// <p>云原生API网关实例ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分组id</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>网络类型： </p><ul><li>Open 公网</li><li>Internal 内网    （暂不支持）</li></ul>
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// <p>ip地址</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>访问控制策略</p>
	AccessControl *NetworkAccessControl `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>GlobalConfig / Custom；不传默认 Custom</p>
	AccessControlSource *string `json:"AccessControlSource,omitnil,omitempty" name:"AccessControlSource"`

	// <p>全局配置ID</p>
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`
}

type ModifyNetworkAccessStrategyRequest struct {
	*tchttp.BaseRequest
	
	// <p>云原生API网关实例ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分组id</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>网络类型： </p><ul><li>Open 公网</li><li>Internal 内网    （暂不支持）</li></ul>
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// <p>ip地址</p>
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// <p>访问控制策略</p>
	AccessControl *NetworkAccessControl `json:"AccessControl,omitnil,omitempty" name:"AccessControl"`

	// <p>GlobalConfig / Custom；不传默认 Custom</p>
	AccessControlSource *string `json:"AccessControlSource,omitnil,omitempty" name:"AccessControlSource"`

	// <p>全局配置ID</p>
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`
}

func (r *ModifyNetworkAccessStrategyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkAccessStrategyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "NetworkType")
	delete(f, "Vip")
	delete(f, "AccessControl")
	delete(f, "AccessControlSource")
	delete(f, "GlobalConfigId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNetworkAccessStrategyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkAccessStrategyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNetworkAccessStrategyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNetworkAccessStrategyResponseParams `json:"Response"`
}

func (r *ModifyNetworkAccessStrategyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkAccessStrategyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkBasicInfoRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网络类型：
	// - Open 公网ipv4
	// - Open-IPv6 公网ipv6
	// - Internal 内网
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// ip地址
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 公网出流量带宽[1,2048]Mbps
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 负载均衡描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 负载均衡的规格类型，支持：
	// - 不传为共享型。
	// - clb.c2.medium：标准型规格
	// - clb.c3.small：高阶型1规格
	// - clb.c3.medium：高阶型2规格
	// - clb.c4.small：超强型1规格
	// - clb.c4.medium：超强型2规格
	// - clb.c4.large：超强型3规格
	// - clb.c4.xlarge：超强型4规格
	SlaType *string `json:"SlaType,omitnil,omitempty" name:"SlaType"`
}

type ModifyNetworkBasicInfoRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网络类型：
	// - Open 公网ipv4
	// - Open-IPv6 公网ipv6
	// - Internal 内网
	NetworkType *string `json:"NetworkType,omitnil,omitempty" name:"NetworkType"`

	// ip地址
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 公网出流量带宽[1,2048]Mbps
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 负载均衡描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 负载均衡的规格类型，支持：
	// - 不传为共享型。
	// - clb.c2.medium：标准型规格
	// - clb.c3.small：高阶型1规格
	// - clb.c3.medium：高阶型2规格
	// - clb.c4.small：超强型1规格
	// - clb.c4.medium：超强型2规格
	// - clb.c4.large：超强型3规格
	// - clb.c4.xlarge：超强型4规格
	SlaType *string `json:"SlaType,omitnil,omitempty" name:"SlaType"`
}

func (r *ModifyNetworkBasicInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkBasicInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "NetworkType")
	delete(f, "Vip")
	delete(f, "InternetMaxBandwidthOut")
	delete(f, "Description")
	delete(f, "SlaType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyNetworkBasicInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyNetworkBasicInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyNetworkBasicInfoResponse struct {
	*tchttp.BaseResponse
	Response *ModifyNetworkBasicInfoResponseParams `json:"Response"`
}

func (r *ModifyNetworkBasicInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyNetworkBasicInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUpstreamNodeStatusRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 访问IP地址或域名
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 访问端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// HEALTHY或UNHEALTHY
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyUpstreamNodeStatusRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 访问IP地址或域名
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// 访问端口
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// HEALTHY或UNHEALTHY
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyUpstreamNodeStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUpstreamNodeStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServiceName")
	delete(f, "Host")
	delete(f, "Port")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyUpstreamNodeStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyUpstreamNodeStatusResponseParams struct {
	// 是否成功
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyUpstreamNodeStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyUpstreamNodeStatusResponseParams `json:"Response"`
}

func (r *ModifyUpstreamNodeStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyUpstreamNodeStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type NacosReplica struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 角色
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 可用区ID
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 可用区ID
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// VPC ID	
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`
}

type NacosServerInterface struct {
	// 接口名
	Interface *string `json:"Interface,omitnil,omitempty" name:"Interface"`
}

type NativeGatewayServerGroup struct {
	// 云原生网关分组唯一id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 分组名
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 描述信息
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 节点规格、节点数信息
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`

	// 网关分组状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 是否是默认分组。
	// 0：否。
	// 1：是。
	IsFirstGroup *int64 `json:"IsFirstGroup,omitnil,omitempty" name:"IsFirstGroup"`

	// 关联策略信息
	BindingStrategy *CloudNativeAPIGatewayStrategy `json:"BindingStrategy,omitnil,omitempty" name:"BindingStrategy"`

	// 网关实例 id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 带宽
	InternetMaxBandwidthOut *int64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// 子网id
	SubnetIds *string `json:"SubnetIds,omitnil,omitempty" name:"SubnetIds"`

	// 分组默认权重
	DefaultWeight *int64 `json:"DefaultWeight,omitnil,omitempty" name:"DefaultWeight"`

	// 弹性节点
	ElasticNumber *uint64 `json:"ElasticNumber,omitnil,omitempty" name:"ElasticNumber"`

	// 是否支持TOA
	SupportTOA *bool `json:"SupportTOA,omitnil,omitempty" name:"SupportTOA"`

	// 是否支持IPV6
	SupportIPV6 *bool `json:"SupportIPV6,omitnil,omitempty" name:"SupportIPV6"`
}

type NativeGatewayServerGroups struct {
	// 总数
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// 分组信息数组。
	GatewayGroupList []*NativeGatewayServerGroup `json:"GatewayGroupList,omitnil,omitempty" name:"GatewayGroupList"`
}

type NativeGatewayServiceSourceItem struct {
	// 网关实例ID
	GatewayID *string `json:"GatewayID,omitnil,omitempty" name:"GatewayID"`

	// 服务来源ID
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// 服务来源名称
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// 服务来源类型
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// 服务来源额外信息
	SourceInfo *SourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// 创建时间
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// 修改时间
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

type NetworkAccessControl struct {
	// 访问模式：Whitelist|Blacklist
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 白名单列表
	CidrWhiteList []*string `json:"CidrWhiteList,omitnil,omitempty" name:"CidrWhiteList"`

	// 黑名单列表
	CidrBlackList []*string `json:"CidrBlackList,omitnil,omitempty" name:"CidrBlackList"`

	// 访问策略来源：GlobalConfig / Custom。Describe 回填；Modify 入参不传默认 Custom。
	// 注意：此字段可能返回 null，表示取不到有效值。
	AccessControlSource *string `json:"AccessControlSource,omitnil,omitempty" name:"AccessControlSource"`

	// 全局配置ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	GlobalConfigId *string `json:"GlobalConfigId,omitnil,omitempty" name:"GlobalConfigId"`

	// 引用配置名（Describe 回填）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// 引用配置的 Type（Describe 回填）
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigType *string `json:"ConfigType,omitnil,omitempty" name:"ConfigType"`

	// 同步状态：pushing / synced / failed（Describe 回填）
	// 注意：此字段可能返回 null，表示取不到有效值。
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// 同步失败原因（Describe 回填）
	// 注意：此字段可能返回 null，表示取不到有效值。
	SyncMessage *string `json:"SyncMessage,omitnil,omitempty" name:"SyncMessage"`
}

// Predefined struct for user
type OpenWafProtectionRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象（接口暂不支持）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 当资源类型 Type 是 Service 或 Route 的时候，传入的服务或路由的列表
	List []*string `json:"List,omitnil,omitempty" name:"List"`
}

type OpenWafProtectionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	//  防护资源的类型。
	// - Global  实例
	// - Service  服务
	// - Route  路由
	// - Object  对象（接口暂不支持）
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 当资源类型 Type 是 Service 或 Route 的时候，传入的服务或路由的列表
	List []*string `json:"List,omitnil,omitempty" name:"List"`
}

func (r *OpenWafProtectionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenWafProtectionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Type")
	delete(f, "List")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "OpenWafProtectionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type OpenWafProtectionResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type OpenWafProtectionResponse struct {
	*tchttp.BaseResponse
	Response *OpenWafProtectionResponseParams `json:"Response"`
}

func (r *OpenWafProtectionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *OpenWafProtectionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type PolarisCLSTopicInfo struct {
	// 日志集ID
	LogSetId *string `json:"LogSetId,omitnil,omitempty" name:"LogSetId"`

	// 日志集名称
	LogSetName *string `json:"LogSetName,omitnil,omitempty" name:"LogSetName"`

	// 日志主题ID
	TopicId *string `json:"TopicId,omitnil,omitempty" name:"TopicId"`

	// 日志主题名称
	TopicName *string `json:"TopicName,omitnil,omitempty" name:"TopicName"`
}

type PolarisLimiterAddress struct {
	// VPC接入IP列表
	IntranetAddress *string `json:"IntranetAddress,omitnil,omitempty" name:"IntranetAddress"`
}

type PublicAddressConfig struct {
	// 公网 ip
	Vip *string `json:"Vip,omitnil,omitempty" name:"Vip"`

	// 公网最大带宽
	InternetMaxBandwidthOut *uint64 `json:"InternetMaxBandwidthOut,omitnil,omitempty" name:"InternetMaxBandwidthOut"`

	// 公网所属分组 id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 公网所属分组名
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 公网负载均衡 id
	NetworkId *string `json:"NetworkId,omitnil,omitempty" name:"NetworkId"`

	// 公网负载均衡描述
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

// Predefined struct for user
type PublishConfigFilesRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件发布
	ConfigFileReleases *ConfigFileRelease `json:"ConfigFileReleases,omitnil,omitempty" name:"ConfigFileReleases"`

	// 控制开启校验配置版本是否已经存在
	StrictEnable *bool `json:"StrictEnable,omitnil,omitempty" name:"StrictEnable"`
}

type PublishConfigFilesRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 配置文件发布
	ConfigFileReleases *ConfigFileRelease `json:"ConfigFileReleases,omitnil,omitempty" name:"ConfigFileReleases"`

	// 控制开启校验配置版本是否已经存在
	StrictEnable *bool `json:"StrictEnable,omitnil,omitempty" name:"StrictEnable"`
}

func (r *PublishConfigFilesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PublishConfigFilesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "ConfigFileReleases")
	delete(f, "StrictEnable")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "PublishConfigFilesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type PublishConfigFilesResponseParams struct {
	// 配置文件发布是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 配置文件发布Id
	ConfigFileReleaseId *string `json:"ConfigFileReleaseId,omitnil,omitempty" name:"ConfigFileReleaseId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type PublishConfigFilesResponse struct {
	*tchttp.BaseResponse
	Response *PublishConfigFilesResponseParams `json:"Response"`
}

func (r *PublishConfigFilesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *PublishConfigFilesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type QpsThreshold struct {
	// 阈值
	Max *int64 `json:"Max,omitnil,omitempty" name:"Max"`

	// qps阈值控制维度,包含:second、minute、hour、day、month、year
	Unit *string `json:"Unit,omitnil,omitempty" name:"Unit"`
}

type RateLimitResponse struct {
	// 自定义响应体
	Body *string `json:"Body,omitnil,omitempty" name:"Body"`

	// Headers
	Headers []*KVMapping `json:"Headers,omitnil,omitempty" name:"Headers"`

	// http状态码
	HttpStatus *int64 `json:"HttpStatus,omitnil,omitempty" name:"HttpStatus"`
}

type ReleaseVersion struct {
	// 配置发布的版本
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 是否生效
	Active *bool `json:"Active,omitnil,omitempty" name:"Active"`

	// 配置发布的ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 配置发布的命名空间
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 配置发布的分组
	Group *string `json:"Group,omitnil,omitempty" name:"Group"`

	// 配置发布的文件名
	FileName *string `json:"FileName,omitnil,omitempty" name:"FileName"`
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerGroupAuthRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>授权资源类型。</p><p>枚举值：</p><ul><li>ModelAPI：模型 API</li><li>MCPServer：MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>对应资源的 ID。</p><ul><li>ResourceType=ModelAPI 时是模型 API ID</li><li>ResourceType=MCPServer 时是 MCP Server ID</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者组 ID 列表（每个 ID 以 cg- 开头），长度 1-10。</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`
}

type RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>授权资源类型。</p><p>枚举值：</p><ul><li>ModelAPI：模型 API</li><li>MCPServer：MCP Server</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>对应资源的 ID。</p><ul><li>ResourceType=ModelAPI 时是模型 API ID</li><li>ResourceType=MCPServer 时是 MCP Server ID</li></ul>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>消费者组 ID 列表（每个 ID 以 cg- 开头），长度 1-10。</p>
	ConsumerGroupIds []*string `json:"ConsumerGroupIds,omitnil,omitempty" name:"ConsumerGroupIds"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "ConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayConsumerGroupAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerGroupAuthResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerGroupAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerInGroupRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者 ID 列表，长度 1-10。</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

type RemoveCloudNativeAPIGatewayConsumerInGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>消费者组 ID（以 cg- 开头）。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者 ID 列表，长度 1-10。</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerInGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "ConsumerIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayConsumerInGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayConsumerInGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayConsumerInGroupResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayConsumerInGroupResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayConsumerInGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayConsumerInGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartSREInstanceRequestParams struct {
	// 微服务引擎实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 重启的环境类型（PROD，DEV，UAT等）
	EnvTypes []*string `json:"EnvTypes,omitnil,omitempty" name:"EnvTypes"`

	// 指定需要重启的实例节点（当前仅支持zk单节点重启）
	NodeName *string `json:"NodeName,omitnil,omitempty" name:"NodeName"`
}

type RestartSREInstanceRequest struct {
	*tchttp.BaseRequest
	
	// 微服务引擎实例Id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 重启的环境类型（PROD，DEV，UAT等）
	EnvTypes []*string `json:"EnvTypes,omitnil,omitempty" name:"EnvTypes"`

	// 指定需要重启的实例节点（当前仅支持zk单节点重启）
	NodeName *string `json:"NodeName,omitnil,omitempty" name:"NodeName"`
}

func (r *RestartSREInstanceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartSREInstanceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EnvTypes")
	delete(f, "NodeName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RestartSREInstanceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RestartSREInstanceResponseParams struct {
	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RestartSREInstanceResponse struct {
	*tchttp.BaseResponse
	Response *RestartSREInstanceResponseParams `json:"Response"`
}

func (r *RestartSREInstanceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RestartSREInstanceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackConfigFileReleasesRequestParams struct {
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 回滚发布
	RollbackConfigFileReleases []*ConfigFileRelease `json:"RollbackConfigFileReleases,omitnil,omitempty" name:"RollbackConfigFileReleases"`
}

type RollbackConfigFileReleasesRequest struct {
	*tchttp.BaseRequest
	
	// TSE实例id
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 回滚发布
	RollbackConfigFileReleases []*ConfigFileRelease `json:"RollbackConfigFileReleases,omitnil,omitempty" name:"RollbackConfigFileReleases"`
}

func (r *RollbackConfigFileReleasesRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackConfigFileReleasesRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "RollbackConfigFileReleases")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RollbackConfigFileReleasesRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackConfigFileReleasesResponseParams struct {
	// 回滚结果
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RollbackConfigFileReleasesResponse struct {
	*tchttp.BaseResponse
	Response *RollbackConfigFileReleasesResponseParams `json:"Response"`
}

func (r *RollbackConfigFileReleasesResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackConfigFileReleasesResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type RouteWafStatus struct {
	// 路由的名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 路由的 ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	//  路由是否开启 WAF 防护
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 方法
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// 路径
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// 域名
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// 路由对应服务的名字
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// 路由对应服务的ID
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`
}

type RoutingDestinationRuleLabel struct {
	// 标签键
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelKey *string `json:"LabelKey,omitnil,omitempty" name:"LabelKey"`

	// 标签值
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValue *string `json:"LabelValue,omitnil,omitempty" name:"LabelValue"`

	// 表达式类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelType *string `json:"LabelType,omitnil,omitempty" name:"LabelType"`

	// 值类型
	// 注意：此字段可能返回 null，表示取不到有效值。
	LabelValueType *string `json:"LabelValueType,omitnil,omitempty" name:"LabelValueType"`
}

type RuleFilter struct {
	// 限流条件的Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// header或query对应的name
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 操作符
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 限流条件的Values
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type SREInstance struct {
	// <p>实例ID</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>版本号</p>
	Edition *string `json:"Edition,omitnil,omitempty" name:"Edition"`

	// <p>状态, 枚举值:creating/create_fail/running/updating/update_fail/restarting/restart_fail/destroying/destroy_fail</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>规格ID</p>
	SpecId *string `json:"SpecId,omitnil,omitempty" name:"SpecId"`

	// <p>副本数</p>
	Replica *int64 `json:"Replica,omitnil,omitempty" name:"Replica"`

	// <p>类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>Vpc iD</p>
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// <p>子网ID</p>
	SubnetIds []*string `json:"SubnetIds,omitnil,omitempty" name:"SubnetIds"`

	// <p>是否开启持久化存储</p>
	EnableStorage *bool `json:"EnableStorage,omitnil,omitempty" name:"EnableStorage"`

	// <p>数据存储方式</p>
	StorageType *string `json:"StorageType,omitnil,omitempty" name:"StorageType"`

	// <p>云硬盘容量</p>
	StorageCapacity *int64 `json:"StorageCapacity,omitnil,omitempty" name:"StorageCapacity"`

	// <p>计费方式</p>
	Paymode *string `json:"Paymode,omitnil,omitempty" name:"Paymode"`

	// <p>EKS集群的ID</p>
	EKSClusterID *string `json:"EKSClusterID,omitnil,omitempty" name:"EKSClusterID"`

	// <p>集群创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>环境配置信息列表</p>
	EnvInfos []*EnvInfo `json:"EnvInfos,omitnil,omitempty" name:"EnvInfos"`

	// <p>引擎所在的区域</p>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>注册引擎是否开启公网</p>
	EnableInternet *bool `json:"EnableInternet,omitnil,omitempty" name:"EnableInternet"`

	// <p>私有网络列表信息</p>
	VpcInfos []*VpcInfo `json:"VpcInfos,omitnil,omitempty" name:"VpcInfos"`

	// <p>服务治理相关信息列表</p>
	ServiceGovernanceInfos []*ServiceGovernanceInfo `json:"ServiceGovernanceInfos,omitnil,omitempty" name:"ServiceGovernanceInfos"`

	// <p>实例的标签信息</p>
	Tags []*KVPair `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>引擎实例是否开启控制台公网访问地址</p>
	EnableConsoleInternet *bool `json:"EnableConsoleInternet,omitnil,omitempty" name:"EnableConsoleInternet"`

	// <p>引擎实例是否开启控制台内网访问地址</p>
	EnableConsoleIntranet *bool `json:"EnableConsoleIntranet,omitnil,omitempty" name:"EnableConsoleIntranet"`

	// <p>引擎实例是否展示参数配置页面</p>
	ConfigInfoVisible *bool `json:"ConfigInfoVisible,omitnil,omitempty" name:"ConfigInfoVisible"`

	// <p>引擎实例控制台默认密码</p>
	ConsoleDefaultPwd *string `json:"ConsoleDefaultPwd,omitnil,omitempty" name:"ConsoleDefaultPwd"`

	// <p>交易付费类型，0后付费/1预付费</p>
	TradeType *int64 `json:"TradeType,omitnil,omitempty" name:"TradeType"`

	// <p>自动续费标记：0表示默认状态(用户未设置，即初始状态)， 1表示自动续费，2表示明确不自动续费</p>
	AutoRenewFlag *int64 `json:"AutoRenewFlag,omitnil,omitempty" name:"AutoRenewFlag"`

	// <p>预付费到期时间</p>
	CurDeadline *string `json:"CurDeadline,omitnil,omitempty" name:"CurDeadline"`

	// <p>隔离开始时间</p>
	IsolateTime *string `json:"IsolateTime,omitnil,omitempty" name:"IsolateTime"`

	// <p>实例地域相关的描述信息</p>
	RegionInfos []*DescribeInstanceRegionInfo `json:"RegionInfos,omitnil,omitempty" name:"RegionInfos"`

	// <p>所在EKS环境，分为common和yunti</p>
	EKSType *string `json:"EKSType,omitnil,omitempty" name:"EKSType"`

	// <p>引擎的产品版本</p>
	FeatureVersion *string `json:"FeatureVersion,omitnil,omitempty" name:"FeatureVersion"`

	// <p>引擎实例是否开启客户端内网访问地址</p>
	EnableClientIntranet *bool `json:"EnableClientIntranet,omitnil,omitempty" name:"EnableClientIntranet"`

	// <p>存储额外配置选项</p>
	StorageOption []*StorageOption `json:"StorageOption,omitnil,omitempty" name:"StorageOption"`

	// <p>Zookeeper的额外环境数据信息</p>
	ZookeeperRegionInfo *ZookeeperRegionInfo `json:"ZookeeperRegionInfo,omitnil,omitempty" name:"ZookeeperRegionInfo"`

	// <p>部署架构</p>
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// <p>全局属性</p>
	GlobalType *string `json:"GlobalType,omitnil,omitempty" name:"GlobalType"`

	// <p>所属组类型</p>
	GroupType *string `json:"GroupType,omitnil,omitempty" name:"GroupType"`

	// <p>组id</p>
	GroupId []*string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>是否为主地域</p>
	IsMainRegion *bool `json:"IsMainRegion,omitnil,omitempty" name:"IsMainRegion"`

	// <p>是否禁止变更</p>
	MutationEnabled *bool `json:"MutationEnabled,omitnil,omitempty" name:"MutationEnabled"`

	// <p>禁止限流</p>
	MaxCapacityLimitEnabled *bool `json:"MaxCapacityLimitEnabled,omitnil,omitempty" name:"MaxCapacityLimitEnabled"`

	// <p>维护窗口</p>
	MaintenanceWindow []*MaintenanceWindow `json:"MaintenanceWindow,omitnil,omitempty" name:"MaintenanceWindow"`

	// <p>标签信息</p>
	TagInfos []*InstanceTagInfo `json:"TagInfos,omitnil,omitempty" name:"TagInfos"`
}

type ServiceGatewaySelector struct {
	// 命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Labels []*Label `json:"Labels,omitnil,omitempty" name:"Labels"`
}

type ServiceGovernanceInfo struct {
	// <p>引擎所在的地域</p>
	EngineRegion *string `json:"EngineRegion,omitnil,omitempty" name:"EngineRegion"`

	// <p>服务治理引擎绑定的kubernetes集群信息</p>
	BoundK8SInfos []*BoundK8SInfo `json:"BoundK8SInfos,omitnil,omitempty" name:"BoundK8SInfos"`

	// <p>服务治理引擎绑定的网络信息</p>
	VpcInfos []*VpcInfo `json:"VpcInfos,omitnil,omitempty" name:"VpcInfos"`

	// <p>当前实例鉴权是否开启</p>
	AuthOpen *bool `json:"AuthOpen,omitnil,omitempty" name:"AuthOpen"`

	// <p>该实例支持的功能，鉴权就是 Auth</p>
	Features []*string `json:"Features,omitnil,omitempty" name:"Features"`

	// <p>主账户名默认为 polaris，该值为主账户的默认密码</p>
	MainPassword *string `json:"MainPassword,omitnil,omitempty" name:"MainPassword"`

	// <p>服务治理pushgateway引擎绑定的网络信息</p>
	PgwVpcInfos []*VpcInfo `json:"PgwVpcInfos,omitnil,omitempty" name:"PgwVpcInfos"`

	// <p>服务治理限流server引擎绑定的网络信息</p>
	LimiterVpcInfos []*VpcInfo `json:"LimiterVpcInfos,omitnil,omitempty" name:"LimiterVpcInfos"`

	// <p>引擎关联CLS日志主题信息</p>
	CLSTopics []*PolarisCLSTopicInfo `json:"CLSTopics,omitnil,omitempty" name:"CLSTopics"`

	// <p>子用户密码</p>
	SubPassword *string `json:"SubPassword,omitnil,omitempty" name:"SubPassword"`

	// <p>是否允许变更</p>
	DisableMutation *bool `json:"DisableMutation,omitnil,omitempty" name:"DisableMutation"`

	// <p>是否开启限流</p>
	MaxCapacityLimitEnabled *bool `json:"MaxCapacityLimitEnabled,omitnil,omitempty" name:"MaxCapacityLimitEnabled"`
}

type ServiceSelector struct {
	// 命名空间
	// 注意：此字段可能返回 null，表示取不到有效值。
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// 服务
	// 注意：此字段可能返回 null，表示取不到有效值。
	Service *string `json:"Service,omitnil,omitempty" name:"Service"`

	// 实例标签
	// 注意：此字段可能返回 null，表示取不到有效值。
	Labels []*Label `json:"Labels,omitnil,omitempty" name:"Labels"`
}

type ServiceWafStatus struct {
	//  服务的名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 服务的 ID
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 服务的类型
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	//  服务是否开启 WAF 防护
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type SourceInfo struct {
	// 微服务引擎接入IP地址信息
	Addresses []*string `json:"Addresses,omitnil,omitempty" name:"Addresses"`

	// 微服务引擎VPC信息
	VpcInfo *SourceInstanceVpcInfo `json:"VpcInfo,omitnil,omitempty" name:"VpcInfo"`

	// 微服务引擎鉴权信息
	Auth *SourceInstanceAuth `json:"Auth,omitnil,omitempty" name:"Auth"`
}

type SourceInstanceAuth struct {
	// 用户名
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// 账户密码
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// 访问凭据 token
	AccessToken *string `json:"AccessToken,omitnil,omitempty" name:"AccessToken"`
}

type SourceInstanceVpcInfo struct {
	// 微服务引擎VPC信息
	VpcID *string `json:"VpcID,omitnil,omitempty" name:"VpcID"`

	// 微服务引擎子网信息
	SubnetID *string `json:"SubnetID,omitnil,omitempty" name:"SubnetID"`
}

type StorageOption struct {
	// 存储对象，分为snap和txn两种
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 存储类型，分为三类CLOUD_PREMIUM/CLOUD_SSD/CLOUD_SSD_PLUS，分别对应高性能云硬盘、SSD云硬盘、增强型SSD云硬盘
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// 存储容量，[50, 3200]的范围
	Capacity *uint64 `json:"Capacity,omitnil,omitempty" name:"Capacity"`
}

type TSEGatewaySelector struct {
	// 网关引擎实例ID
	// 注意：此字段可能返回 null，表示取不到有效值。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关服务
	// 注意：此字段可能返回 null，表示取不到有效值。
	Services []*string `json:"Services,omitnil,omitempty" name:"Services"`
}

type TagKVFilter struct {
	// <p>标签 Key，长度 1~64</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签 Value，长度 1~128</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
}

type TrafficGray struct {
	// 流量灰度规则，按比例灰度或预热方式
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// 按比例灰度的百分比值1-100
	Percent *int64 `json:"Percent,omitnil,omitempty" name:"Percent"`

	// 预热的间隔
	IntervalSecond *int64 `json:"IntervalSecond,omitnil,omitempty" name:"IntervalSecond"`

	// 预热的曲度
	Curvature *int64 `json:"Curvature,omitnil,omitempty" name:"Curvature"`
}

// Predefined struct for user
type UnbindAutoScalerResourceStrategyFromGroupsRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 网关分组ID列表
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

type UnbindAutoScalerResourceStrategyFromGroupsRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 策略ID
	StrategyId *string `json:"StrategyId,omitnil,omitempty" name:"StrategyId"`

	// 网关分组ID列表
	GroupIds []*string `json:"GroupIds,omitnil,omitempty" name:"GroupIds"`
}

func (r *UnbindAutoScalerResourceStrategyFromGroupsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindAutoScalerResourceStrategyFromGroupsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StrategyId")
	delete(f, "GroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindAutoScalerResourceStrategyFromGroupsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindAutoScalerResourceStrategyFromGroupsResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindAutoScalerResourceStrategyFromGroupsResponse struct {
	*tchttp.BaseResponse
	Response *UnbindAutoScalerResourceStrategyFromGroupsResponseParams `json:"Response"`
}

func (r *UnbindAutoScalerResourceStrategyFromGroupsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindAutoScalerResourceStrategyFromGroupsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayCertificateInfoRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 绑定的域名列表
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// 证书名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type UpdateCloudNativeAPIGatewayCertificateInfoRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 绑定的域名列表
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// 证书名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

func (r *UpdateCloudNativeAPIGatewayCertificateInfoRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayCertificateInfoRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "BindDomains")
	delete(f, "Name")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCloudNativeAPIGatewayCertificateInfoRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayCertificateInfoResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCloudNativeAPIGatewayCertificateInfoResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCloudNativeAPIGatewayCertificateInfoResponseParams `json:"Response"`
}

func (r *UpdateCloudNativeAPIGatewayCertificateInfoResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayCertificateInfoResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpdateCloudNativeAPIGatewayResult struct {
	// 云原生API网关ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 云原生网关状态。
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 任务ID
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewaySpecRequestParams struct {
	// 云原生API网关实例ID。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网关分组节点规格配置。
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`
}

type UpdateCloudNativeAPIGatewaySpecRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	// 只支持后付费实例
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关分组id
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// 网关分组节点规格配置。
	NodeConfig *CloudNativeAPIGatewayNodeConfig `json:"NodeConfig,omitnil,omitempty" name:"NodeConfig"`
}

func (r *UpdateCloudNativeAPIGatewaySpecRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewaySpecRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "NodeConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCloudNativeAPIGatewaySpecRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewaySpecResponseParams struct {
	// 更新云原生API网关实例规格的响应结果。
	Result *UpdateCloudNativeAPIGatewayResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCloudNativeAPIGatewaySpecResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCloudNativeAPIGatewaySpecResponseParams `json:"Response"`
}

func (r *UpdateCloudNativeAPIGatewaySpecResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewaySpecResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateEngineInternetAccessRequestParams struct {
	// 引擎ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 引擎类型
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// 是否开启客户端公网访问，true开 false关
	EnableClientInternetAccess *bool `json:"EnableClientInternetAccess,omitnil,omitempty" name:"EnableClientInternetAccess"`
}

type UpdateEngineInternetAccessRequest struct {
	*tchttp.BaseRequest
	
	// 引擎ID
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// 引擎类型
	EngineType *string `json:"EngineType,omitnil,omitempty" name:"EngineType"`

	// 是否开启客户端公网访问，true开 false关
	EnableClientInternetAccess *bool `json:"EnableClientInternetAccess,omitnil,omitempty" name:"EnableClientInternetAccess"`
}

func (r *UpdateEngineInternetAccessRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateEngineInternetAccessRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "InstanceId")
	delete(f, "EngineType")
	delete(f, "EnableClientInternetAccess")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateEngineInternetAccessRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateEngineInternetAccessResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateEngineInternetAccessResponse struct {
	*tchttp.BaseResponse
	Response *UpdateEngineInternetAccessResponseParams `json:"Response"`
}

func (r *UpdateEngineInternetAccessResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateEngineInternetAccessResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUpstreamHealthCheckConfigRequestParams struct {
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 健康检查配置
	HealthCheckConfig *UpstreamHealthCheckConfig `json:"HealthCheckConfig,omitnil,omitempty" name:"HealthCheckConfig"`
}

type UpdateUpstreamHealthCheckConfigRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 网关服务名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 健康检查配置
	HealthCheckConfig *UpstreamHealthCheckConfig `json:"HealthCheckConfig,omitnil,omitempty" name:"HealthCheckConfig"`
}

func (r *UpdateUpstreamHealthCheckConfigRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUpstreamHealthCheckConfigRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "HealthCheckConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateUpstreamHealthCheckConfigRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUpstreamHealthCheckConfigResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateUpstreamHealthCheckConfigResponse struct {
	*tchttp.BaseResponse
	Response *UpdateUpstreamHealthCheckConfigResponseParams `json:"Response"`
}

func (r *UpdateUpstreamHealthCheckConfigResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUpstreamHealthCheckConfigResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUpstreamTargetsRequestParams struct {
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称或ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例列表
	Targets []*KongTarget `json:"Targets,omitnil,omitempty" name:"Targets"`
}

type UpdateUpstreamTargetsRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 服务名称或ID
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 实例列表
	Targets []*KongTarget `json:"Targets,omitnil,omitempty" name:"Targets"`
}

func (r *UpdateUpstreamTargetsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUpstreamTargetsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "Targets")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateUpstreamTargetsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateUpstreamTargetsResponseParams struct {
	// 是否更新成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateUpstreamTargetsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateUpstreamTargetsResponseParams `json:"Response"`
}

func (r *UpdateUpstreamTargetsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateUpstreamTargetsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type UpstreamHealthCheckConfig struct {
	// 开启主动健康检查
	EnableActiveHealthCheck *bool `json:"EnableActiveHealthCheck,omitnil,omitempty" name:"EnableActiveHealthCheck"`

	// 主动健康检查配置
	ActiveHealthCheck *KongActiveHealthCheck `json:"ActiveHealthCheck,omitnil,omitempty" name:"ActiveHealthCheck"`

	// 开启被动健康检查
	EnablePassiveHealthCheck *bool `json:"EnablePassiveHealthCheck,omitnil,omitempty" name:"EnablePassiveHealthCheck"`

	// 被动健康检查配置
	PassiveHealthCheck *KongPassiveHealthCheck `json:"PassiveHealthCheck,omitnil,omitempty" name:"PassiveHealthCheck"`

	// 连续健康阈值，单位：次
	Successes *uint64 `json:"Successes,omitnil,omitempty" name:"Successes"`

	// 连续异常阈值，单位：次	
	Failures *uint64 `json:"Failures,omitnil,omitempty" name:"Failures"`

	// 超时阈值，单位：次
	Timeouts *uint64 `json:"Timeouts,omitnil,omitempty" name:"Timeouts"`

	// 健康HTTP状态码
	HealthyHttpStatuses []*uint64 `json:"HealthyHttpStatuses,omitnil,omitempty" name:"HealthyHttpStatuses"`

	// 异常HTTP状态码
	UnhealthyHttpStatuses []*uint64 `json:"UnhealthyHttpStatuses,omitnil,omitempty" name:"UnhealthyHttpStatuses"`

	// 健康检查监控上报的数据屏蔽权重为0的节点
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: IgnoreZeroWeightNodes is deprecated.
	IgnoreZeroWeightNodes *bool `json:"IgnoreZeroWeightNodes,omitnil,omitempty" name:"IgnoreZeroWeightNodes"`

	// 健康检查支持权重为0节点
	ZeroWeightHeathCheck *bool `json:"ZeroWeightHeathCheck,omitnil,omitempty" name:"ZeroWeightHeathCheck"`
}

type VpcInfo struct {
	// Vpc Id
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 内网访问地址
	IntranetAddress *string `json:"IntranetAddress,omitnil,omitempty" name:"IntranetAddress"`

	// 负载均衡均衡接入点子网ID
	LbSubnetId *string `json:"LbSubnetId,omitnil,omitempty" name:"LbSubnetId"`
}

type ZooKeeperConfigInfo struct {
	// 参数名称
	ConfigName *string `json:"ConfigName,omitnil,omitempty" name:"ConfigName"`

	// 当前运行参数值
	CurrentValue *string `json:"CurrentValue,omitnil,omitempty" name:"CurrentValue"`

	// 配置的类型说明	
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigType *string `json:"ConfigType,omitnil,omitempty" name:"ConfigType"`

	// 配置类型的限制描述
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConfigTypeLimit *string `json:"ConfigTypeLimit,omitnil,omitempty" name:"ConfigTypeLimit"`

	// 默认运行参数值
	// 注意：此字段可能返回 null，表示取不到有效值。
	DefaultValue *string `json:"DefaultValue,omitnil,omitempty" name:"DefaultValue"`

	// 参数描述说明
	// 注意：此字段可能返回 null，表示取不到有效值。
	Desc *string `json:"Desc,omitnil,omitempty" name:"Desc"`

	// true表示只读，不支持修改
	// 注意：此字段可能返回 null，表示取不到有效值。
	ReadOnly *bool `json:"ReadOnly,omitnil,omitempty" name:"ReadOnly"`

	// 对应的分组:zoo、sasl、env
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupName *string `json:"GroupName,omitnil,omitempty" name:"GroupName"`

	// 依赖的配置项，需要同时满足
	// 注意：此字段可能返回 null，表示取不到有效值。
	DependencyConfigs *string `json:"DependencyConfigs,omitnil,omitempty" name:"DependencyConfigs"`

	// 分组中文显示名称
	// 注意：此字段可能返回 null，表示取不到有效值。
	GroupNameDesc *string `json:"GroupNameDesc,omitnil,omitempty" name:"GroupNameDesc"`
}

type ZookeeperRegionInfo struct {
	// 部署架构信息
	// 
	// - SingleRegion: 普通单地域
	// - MultiRegion: 普通多地域场景
	// - MasterSlave: 两地域，主备地域场景
	DeployMode *string `json:"DeployMode,omitnil,omitempty" name:"DeployMode"`

	// 主地域的额外信息
	MainRegion *ZookeeperRegionMyIdInfo `json:"MainRegion,omitnil,omitempty" name:"MainRegion"`

	// 其他地域的额外信息
	OtherRegions []*ZookeeperRegionMyIdInfo `json:"OtherRegions,omitnil,omitempty" name:"OtherRegions"`
}

type ZookeeperRegionMyIdInfo struct {
	// 地域信息
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`

	// myid 的起始号段
	MyIdStart *int64 `json:"MyIdStart,omitnil,omitempty" name:"MyIdStart"`

	// myid 的结束号段
	MyIdEnd *int64 `json:"MyIdEnd,omitnil,omitempty" name:"MyIdEnd"`
}

type ZookeeperReplica struct {
	// 名称
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 角色
	Role *string `json:"Role,omitnil,omitempty" name:"Role"`

	// 状态
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// 子网ID
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`

	// 可用区ID
	Zone *string `json:"Zone,omitnil,omitempty" name:"Zone"`

	// 可用区ID
	ZoneId *string `json:"ZoneId,omitnil,omitempty" name:"ZoneId"`

	// 别名
	AliasName *string `json:"AliasName,omitnil,omitempty" name:"AliasName"`

	// VPC ID
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`
}

type ZookeeperServerInterface struct {
	// 接口名
	Interface *string `json:"Interface,omitnil,omitempty" name:"Interface"`
}