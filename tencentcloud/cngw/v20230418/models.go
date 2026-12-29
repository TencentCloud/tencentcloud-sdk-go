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

package v20230418

import (
    tcerr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
    tchttp "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/http"
    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/json"
)

type AIGWACLSubject struct {
	// <p>鉴权主体ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>鉴权主体名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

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

type AIGWChangeSummary struct {
	// <p>破坏性变更数</p>
	Breaking *uint64 `json:"Breaking,omitnil,omitempty" name:"Breaking"`

	// <p>兼容性变更数</p>
	Compatible *uint64 `json:"Compatible,omitnil,omitempty" name:"Compatible"`
}

type AIGWCommonResult struct {
	// <p>是否成功</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`
}

type AIGWConsumerGroupAIQuotaAllocationResult struct {
	// <p>下级分支有效组织配额及本组全部直属成员的已启用配额配置合计。自定义和同步组织均不按 IsPrimary 筛选；按各分支第一层有效预算边界累计，中间节点无有效配额时继续向下展开，同一资源规则只计一次。不包含本组自身规则，不是实际用量。</p>
	AllocatedQuota *int64 `json:"AllocatedQuota,omitnil,omitempty" name:"AllocatedQuota"`

	// <p>建议可配置总限额。自定义和同步组织均按全部父路径寻找同类型、同周期的最近有效配额祖先，扣除各祖先其他分支和直属成员的有效分配后，取各路径建议值的最小值。排除当前子树原占用，仍能从其他分支到达的共享资源继续计入并去重。所有父路径均无有效祖先配额时省略，表示无上级限额约束；0 表示建议空间耗尽。不是可追加量，不作为保存校验。</p>
	SuggestedQuotaLimit *int64 `json:"SuggestedQuotaLimit,omitnil,omitempty" name:"SuggestedQuotaLimit"`
}

type AIGWConsumerGroupAIQuotaListResult struct {
	// <p>筛选后、分页前的规则总数。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>分页配额明细，空结果为 []。</p>
	DataList []*AIGWQuotaRelationListItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>关系范围及 QuotaType / PeriodUnit 筛选后的告警统计，不受 AlarmLevels 或分页影响。</p>
	AlarmStatistics *AIGWQuotaAlarmStatistics `json:"AlarmStatistics,omitnil,omitempty" name:"AlarmStatistics"`

	// <p>当前组织目录版本的不透明摘要，仅用于诊断，不是保存参数或并发锁。</p>
	OrganizationRevision *string `json:"OrganizationRevision,omitnil,omitempty" name:"OrganizationRevision"`
}

type AIGWConsumerGroupBrief struct {
	// <p>消费者组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>消费者组Id</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>消费者组（组织节点）的当前展示路径，可选。TokenUsageList 在网关版本不低于 3.9.8 时，从 Kong CP 当前目录补齐，用于展示当前直接所属组的位置；多父节点使用确定性路径。更早版本、无可用路径或未补齐此元数据的接口可省略；前端缺省时回退 Name。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`
}

type AIGWConsumerModelScope struct {
	// <p>消费者模型生效范围类型</p><p>枚举值：</p><ul><li>INHERIT： 继承所在消费者组的生效模型范围</li><li>ALLOWLIST： 自定义白名单，必须 ⊆ 所在组针对该资源的生效模型集合</li></ul>
	ScopeType *string `json:"ScopeType,omitnil,omitempty" name:"ScopeType"`

	// <p>模型授权白名单列表</p>
	AllowList []*string `json:"AllowList,omitnil,omitempty" name:"AllowList"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type AIGWCreateMCPRouteResult struct {
	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>结果</p>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`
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

type AIGWDBMappingConfig struct {
	// <p>映射模式</p><p>枚举值：</p><ul><li>table： 表级</li><li>database： 库级</li></ul>
	Mode *string `json:"Mode,omitnil,omitempty" name:"Mode"`

	// <p>数据库服务来源 ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>绑定的库名</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>来源显示名</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`
}

type AIGWESConfig struct {
	// <p>ip地址</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>ES用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>ES密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>ES推理模型Id</p>
	ModelId *string `json:"ModelId,omitnil,omitempty" name:"ModelId"`

	// <p>ES 配置ID</p>
	ESConfigId *string `json:"ESConfigId,omitnil,omitempty" name:"ESConfigId"`

	// <p>ES 配置名称</p>
	ESConfigName *string `json:"ESConfigName,omitnil,omitempty" name:"ESConfigName"`
}

type AIGWExactCacheConfig struct {
	// <p>开启精确缓存</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>缓存超时时间</p>
	TTL *int64 `json:"TTL,omitnil,omitempty" name:"TTL"`

	// <p>缓存策略</p>
	CacheKeyStrategy *string `json:"CacheKeyStrategy,omitnil,omitempty" name:"CacheKeyStrategy"`

	// <p>缓存维度</p><p>枚举值：</p><ul><li>OnlyMessage： 仅消息</li><li>MessageWithTool： 消息和工具</li></ul>
	CacheKeyDimension *string `json:"CacheKeyDimension,omitnil,omitempty" name:"CacheKeyDimension"`

	// <p>最大对话深度</p>
	MaxChainDepth *int64 `json:"MaxChainDepth,omitnil,omitempty" name:"MaxChainDepth"`

	// <p>redis配置</p>
	RedisConfig *AIGWRedisConfig `json:"RedisConfig,omitnil,omitempty" name:"RedisConfig"`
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

type AIGWGatewayVerifyConfig struct {
	// <p>是否开启网关验签</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>网关验签类型</p><p>枚举值：</p><ul><li>OAuth： OAuth2</li></ul>
	VerifyType *string `json:"VerifyType,omitnil,omitempty" name:"VerifyType"`

	// <p>OAuth2验签配置</p>
	OAuthConfig *AIGWGatewayVerifyOAuthConfig `json:"OAuthConfig,omitnil,omitempty" name:"OAuthConfig"`
}

type AIGWGatewayVerifyOAuthConfig struct {
	// <p>令牌校验方式</p><p>枚举值：</p><ul><li>JWTJWKS： JWTJWKS</li><li>Introspection： Introspection</li></ul><p>切换方式后另一方式专属字段不生效</p>
	VerifyMethod *string `json:"VerifyMethod,omitnil,omitempty" name:"VerifyMethod"`

	// <p>令牌签发者，校验 iss；VerifyMethod=JWTJWKS 时必填</p>
	Issuer *string `json:"Issuer,omitnil,omitempty" name:"Issuer"`

	// <p>JWKS 地址</p><p>入参限制：VerifyMethod=JWTJWKS 时必填</p>
	JwksUri *string `json:"JwksUri,omitnil,omitempty" name:"JwksUri"`

	// <p>校验 aud</p>
	Audience *string `json:"Audience,omitnil,omitempty" name:"Audience"`

	// <p>JWKS 缓存秒数，默认 3600，必须大于 0</p><p>默认值：3600</p>
	JwksCacheTtl *uint64 `json:"JwksCacheTtl,omitnil,omitempty" name:"JwksCacheTtl"`

	// <p>令牌内省端点</p><p>入参限制：VerifyMethod=Introspection 时必填</p>
	IntrospectionEndpoint *string `json:"IntrospectionEndpoint,omitnil,omitempty" name:"IntrospectionEndpoint"`

	// <p>调用内省端点的 Client ID</p><p>入参限制：VerifyMethod=Introspection 时必填</p>
	IntrospectionClientId *string `json:"IntrospectionClientId,omitnil,omitempty" name:"IntrospectionClientId"`

	// <p>调用内省端点的 Client Secret</p><p>入参限制：VerifyMethod=Introspection 时必填</p><p>加密落库，查询时无论 Enable 状态均脱敏</p>
	IntrospectionClientSecret *string `json:"IntrospectionClientSecret,omitnil,omitempty" name:"IntrospectionClientSecret"`

	// <p>内省结果缓存秒数</p><p>默认值：60</p><p>0 表示不缓存</p>
	IntrospectionCacheTtl *uint64 `json:"IntrospectionCacheTtl,omitnil,omitempty" name:"IntrospectionCacheTtl"`

	// <p>逗号分隔的 scope 白名单；令牌需命中其一，否则 401</p>
	ScopeWhitelist *string `json:"ScopeWhitelist,omitnil,omitempty" name:"ScopeWhitelist"`

	// <p>读取调用方令牌的 Header 名</p><p>默认值：Authorization</p>
	TokenHeader *string `json:"TokenHeader,omitnil,omitempty" name:"TokenHeader"`
}

type AIGWGroupToolItem struct {
	// <p>MCP Tool所属的MCP Server的ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP Tool的ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP Tool在分组内的名称</p>
	AliasName *string `json:"AliasName,omitnil,omitempty" name:"AliasName"`

	// <p>MCP Tool在分组里的添加时间</p><p>参数格式：YYYY-MM-DD HH:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>MCP Tool的描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP Tool所属的MCP Server的名称</p>
	ServerName *string `json:"ServerName,omitnil,omitempty" name:"ServerName"`

	// <p>MCP Tool的状态</p><p>枚举值：</p><ul><li>Enable： 启用</li><li>Disable： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>MCP Tool的名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`
}

type AIGWHeaderRule struct {
	// <p>Header的Key</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>Header匹配规则</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	MatchType *string `json:"MatchType,omitnil,omitempty" name:"MatchType"`

	// <p>Header匹配的值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AIGWHealthCheckSetting struct {
	// <p>健康检查类型</p><p>枚举值：</p><ul><li>MCP： 标准mcp</li><li>HTTP： http</li></ul>
	HealthCheckType *string `json:"HealthCheckType,omitnil,omitempty" name:"HealthCheckType"`

	// <p>检查间隔</p>
	HealthCheckIntervalSecond *uint64 `json:"HealthCheckIntervalSecond,omitnil,omitempty" name:"HealthCheckIntervalSecond"`

	// <p>检查超时时间</p>
	HealthCheckTimeout *uint64 `json:"HealthCheckTimeout,omitnil,omitempty" name:"HealthCheckTimeout"`

	// <p>检查失败阈值</p>
	HealthCheckFailThreshold *uint64 `json:"HealthCheckFailThreshold,omitnil,omitempty" name:"HealthCheckFailThreshold"`

	// <p>检查恢复阈值</p>
	HealthCheckRecoverThreshold *uint64 `json:"HealthCheckRecoverThreshold,omitnil,omitempty" name:"HealthCheckRecoverThreshold"`

	// <p>检查路径</p>
	HealthCheckPath *string `json:"HealthCheckPath,omitnil,omitempty" name:"HealthCheckPath"`

	// <p>检查方法</p>
	HealthCheckMethod *string `json:"HealthCheckMethod,omitnil,omitempty" name:"HealthCheckMethod"`

	// <p>健康检查自定义范围状态码，每项格式 ^\d{3}-\d{3}$；200 ≤ start ≤ end ≤ 599；最多 10 个</p>
	HealthyHttpStatusRanges []*string `json:"HealthyHttpStatusRanges,omitnil,omitempty" name:"HealthyHttpStatusRanges"`

	// <p>健康检查自定义状态码数组，200 ≤ code ≤ 599；最多 20 个；</p>
	HealthyHttpStatuses []*int64 `json:"HealthyHttpStatuses,omitnil,omitempty" name:"HealthyHttpStatuses"`

	// <p>状态码模式</p><p>枚举值：</p><ul><li>default： 内置默认判定（2xx），不接受非空集合</li><li>custom： 自定义集合，集合为空表示全部不命中。不传=沿用存量</li></ul>
	HealthyStatusMode *string `json:"HealthyStatusMode,omitnil,omitempty" name:"HealthyStatusMode"`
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

type AIGWJWTAuthPluginConfig struct {
	// <p>签名的header名称列表</p>
	HeaderNames []*string `json:"HeaderNames,omitnil,omitempty" name:"HeaderNames"`

	// <p>签名的cookie名称列表</p>
	CookieNames []*string `json:"CookieNames,omitnil,omitempty" name:"CookieNames"`

	// <p>签名的URL参数名称列表</p>
	URIParamNames []*string `json:"URIParamNames,omitnil,omitempty" name:"URIParamNames"`

	// <p>消费者标识</p>
	KeyClaimName *string `json:"KeyClaimName,omitnil,omitempty" name:"KeyClaimName"`

	// <p>标准消费者校验</p><p>枚举值：</p><ul><li>exp： exp</li><li>nbf： nbf</li></ul>
	ClaimsToVerify []*string `json:"ClaimsToVerify,omitnil,omitempty" name:"ClaimsToVerify"`

	// <p>最大有效期</p>
	MaximumExpiration *int64 `json:"MaximumExpiration,omitnil,omitempty" name:"MaximumExpiration"`

	// <p>是否Base64编码</p>
	SecretIsBase64 *bool `json:"SecretIsBase64,omitnil,omitempty" name:"SecretIsBase64"`

	// <p>CORS预检验证</p>
	RunOnPreFlight *bool `json:"RunOnPreFlight,omitnil,omitempty" name:"RunOnPreFlight"`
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

type AIGWLLMCacheConfig struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名称</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>是否启用</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>精确缓存配置</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>语义缓存配置</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>开启缓存隔离</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>缓存隔离维度</p>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>仅缓存成功请求</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>缓存header标识</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`

	// <p>缓存类型列表</p>
	CacheTypes []*string `json:"CacheTypes,omitnil,omitempty" name:"CacheTypes"`

	// <p>创建时间</p><p>参数格式：yyyy-MM-dd HH-mm-ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>修改时间</p><p>参数格式：yyyy-MM-dd HH-mm-ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`
}

type AIGWLLMCacheConfigList struct {
	// <p>数据列表</p>
	DataList []*AIGWLLMCacheConfig `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMCacheConfigStatistics struct {
	// <p>启用的总数</p>
	EnabledCount *int64 `json:"EnabledCount,omitnil,omitempty" name:"EnabledCount"`

	// <p>精确缓存数量</p>
	ExactCacheCount *int64 `json:"ExactCacheCount,omitnil,omitempty" name:"ExactCacheCount"`

	// <p>语义缓存数量</p>
	SemanticCacheCount *int64 `json:"SemanticCacheCount,omitnil,omitempty" name:"SemanticCacheCount"`

	// <p>缓存配置总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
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

type AIGWLLMIPRestrictionResult struct {
	// <p>是否开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>限制类型</p><p>枚举值：</p><ul><li>whiteList： 白名单</li><li>blackList： 黑名单</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>IP 或 CIDR 列表，每项须为合法 IP/CIDR（支持 IPv4/IPv6）</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

type AIGWLLMModelBillingCatalog struct {
	// 目录稳定ID，新ID为32位无连字符UUID，客户端使用返回值。
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// 目录版本，保存单价时原样提交。
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// 供应商type标识。
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// 模型ID。
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// 目录模型展示名。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// 非Chat场景：Embedding / Rerank / Video / ASR / TTS / Image。
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// 可选计价单位数组，非空且不重复，仅包含同量纲已适配单位；创建单价选择一个PriceUnit提交。
	PriceUnits []*string `json:"PriceUnits,omitnil,omitempty" name:"PriceUnits"`

	// 操作展示信息，不参与计费选择。
	SupportedOperations []*string `json:"SupportedOperations,omitnil,omitempty" name:"SupportedOperations"`

	// 固定计费项定义，不返回Unit、Metric或Conditions。
	PriceItemDefinitions []*AIGWLLMModelBillingItemDefinition `json:"PriceItemDefinitions,omitnil,omitempty" name:"PriceItemDefinitions"`

	// 最低网关版本，本期多模态计价至少为3.9.9。
	MinGatewayVersion *string `json:"MinGatewayVersion,omitnil,omitempty" name:"MinGatewayVersion"`

	// 目录是否可用，当前只返回可用项。
	Available *bool `json:"Available,omitnil,omitempty" name:"Available"`

	// 不可用原因；当前会过滤不可用目录，此字段通常省略。
	UnavailableReason *string `json:"UnavailableReason,omitnil,omitempty" name:"UnavailableReason"`
}

type AIGWLLMModelBillingCatalogsResult struct {
	// 分页后的可用目录列表。
	Items []*AIGWLLMModelBillingCatalog `json:"Items,omitnil,omitempty" name:"Items"`

	// 分页前目录总数。
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMModelBillingItemDefinition struct {
	// 固定计费项编码。
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// 计费项或固定档位的展示说明。
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`
}

type AIGWLLMModelPrice struct {
	// <p>模型单价UUID</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>模型供应商名称</p>
	ProviderName *string `json:"ProviderName,omitnil,omitempty" name:"ProviderName"`

	// <p>自定义模型供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>绑定的自定义供应商 ID。未绑定时不返回。</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>模型单价货币单位</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul><p>当前仅支持CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>计价单位支持 Per1KTokens、Per1MTokens、PerSecond、PerMinute、Per1KCharacters、Per10KCharacters、PerImage、PerRequest、PerCredit（按积分），新格式的所有计费项共用目录 PriceUnits 中的一个单位。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>单价类型支持 Fixed、Tiered、TimeBased，多模态计价为 Fixed。</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>模型命中缓存输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型单价配置创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>模型单价配置更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>模型阶梯价配置</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>官方当前价格状态</p>
	OfficialPriceStatus *AIGWOfficialModelPriceItem `json:"OfficialPriceStatus,omitnil,omitempty" name:"OfficialPriceStatus"`

	// <p>额外参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>模型供应商</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>分时段计费单价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计价未命中任何时段时使用的默认价格</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>模型计价场景为 Chat、Embedding、Rerank、Video、ASR、TTS 或 Image。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>模型单价绑定的计费目录 ID。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>模型单价绑定的计费目录版本。</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>已配置的计费项及单价，所有计费项共用 PriceUnit。</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`

	// <p>供应商 ID，优先返回绑定的自定义供应商 ID，否则返回目录 ID（查不到时省略）。</p>
	ProviderId *string `json:"ProviderId,omitnil,omitempty" name:"ProviderId"`
}

type AIGWLLMModelPriceBillingItem struct {
	// 目录返回的固定计费项编码，不支持自定义条件表达式。
	ItemCode *string `json:"ItemCode,omitnil,omitempty" name:"ItemCode"`

	// 非负十进制人民币单价字符串，最多8位整数和8位小数，允许零价，不支持科学计数法。
	Price *string `json:"Price,omitnil,omitempty" name:"Price"`
}

type AIGWLLMModelPriceCreationResult struct {
	// <p>创建模型单价配置是否成功</p><p>枚举值：</p><ul><li>true： 创建成功</li><li>false： 创建失败</li></ul>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>模型单价Id</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

type AIGWLLMModelPriceListResult struct {
	// <p>模型单价配置列表</p>
	DataList []*AIGWLLMModelPrice `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>当前筛选条件下分页前的供应商列表，按供应商类型升序。</p>
	ProviderList []*AIGWLLMModelPriceProvider `json:"ProviderList,omitnil,omitempty" name:"ProviderList"`

	// <p>记录总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWLLMModelPriceProvider struct {
	// <p>供应商类型标识，如 openai。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>供应商名称</p>
	ProviderName *string `json:"ProviderName,omitnil,omitempty" name:"ProviderName"`
}

type AIGWLLMModelPriceTier struct {
	// <p>阶梯价阶梯索引</p><p>取值范围：[1, 5]</p>
	TierIndex *int64 `json:"TierIndex,omitnil,omitempty" name:"TierIndex"`

	// <p>最小输入Token数</p>
	MinPromptTokens *int64 `json:"MinPromptTokens,omitnil,omitempty" name:"MinPromptTokens"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>最大输入Token数</p>
	MaxPromptTokens *int64 `json:"MaxPromptTokens,omitnil,omitempty" name:"MaxPromptTokens"`

	// <p>缓存命中模型输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`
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

type AIGWLLMParamRewriteAction struct {
	// <p>动作。取值：</p><ul><li>add：仅当目标不存在时写入</li><li>set：覆盖已有值，不存在则创建</li><li>remove：删除</li><li>rename：重命名<br>与旧接口相同。旧结构的 rename 仅响应 Body 支持，新路径写在 Value。有序规则的 rename 新路径写在 NewKey，不要传 Type 和 Value。</li></ul>
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// <p>参数路径。最大 128 字符。未转义的点号表示分层，反斜杠加点表示键名里的点。不支持数组下标。旧结构中，请求 Body 最多 1 个未转义点号，响应 Body 最多 2 个。有序规则的路径最多 5 段。查询参数不能分层，只允许字母、数字、下划线和中划线。</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>参数类型。取值：</p><ul><li>string：字符串</li><li>number：数字</li><li>boolean：布尔</li><li>json：对象或数组</li><li>unset：仅 Legacy 为 true 的兼容动作使用<br>add 和 set 必填。remove 和 rename 不要传。查询参数只允许 string。</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>参数值。按 JSON 书写，长度不超过 4096 字节。字符串、数字、布尔、对象或数组直接写 JSON 值。等于和不等于时必填；存在、不存在和删除时不要传。旧结构重命名时，该字段是新的参数路径字符串。有序规则重命名使用 NewKey，不要传本字段。</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`

	// <p>重命名后的参数路径。最大 128 字符。仅动作为 rename 时必填，不能与原路径相同，也不能互为父子路径。其他动作不要传。</p>
	NewKey *string `json:"NewKey,omitnil,omitempty" name:"NewKey"`

	// <p>是否来自旧结构。true 表示该配置或动作由旧结构转换而来，类型为 unset，可以按旧结构写回。不改变 add 和 set 的执行方式。false 表示调用方直接提交的有序规则。</p>
	Legacy *bool `json:"Legacy,omitnil,omitempty" name:"Legacy"`
}

type AIGWLLMParamRewriteCondition struct {
	// 位置。规则取值：
	// - req-body：请求 Body
	// - req-query：请求 Query
	// - resp-body：响应 Body
	// 条件还可以取 req-header、resp-header。请求阶段只能使用请求侧位置，响应阶段只能使用响应侧位置。Header 键名不区分大小写。
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// 参数路径。最大 128 字符。未转义的点号表示分层，反斜杠加点表示键名里的点。不支持数组下标。旧结构中，请求 Body 最多 1 个未转义点号，响应 Body 最多 2 个。有序规则的路径最多 5 段。查询参数不能分层，只允许字母、数字、下划线和中划线。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 比较方式。取值：
	// - eq：等于
	// - ne：不等于
	// - exists：字段存在
	// - absent：字段不存在
	// 等于和不等于需要 Value。存在和不存在不要传 Value。
	Operator *string `json:"Operator,omitnil,omitempty" name:"Operator"`

	// 条件值类型。取值：string、number、boolean、json。等于和不等于未传时按 string 处理。
	ValueType *string `json:"ValueType,omitnil,omitempty" name:"ValueType"`

	// 参数值。按 JSON 书写，长度不超过 4096 字节。字符串、数字、布尔、对象或数组直接写 JSON 值。等于和不等于时必填；存在、不存在和删除时不要传。旧结构重命名时，该字段是新的参数路径字符串。有序规则重命名使用 NewKey，不要传本字段。
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AIGWLLMParamRewriteConfigV2 struct {
	// 规则格式。取值：v2。
	Schema *string `json:"Schema,omitnil,omitempty" name:"Schema"`

	// 是否启用参数改写。true 表示启用，false 表示停用。停用后已保存的规则不生效。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 是否来自旧结构。true 表示该配置或动作由旧结构转换而来，类型为 unset，可以按旧结构写回。不改变 add 和 set 的执行方式。false 表示调用方直接提交的有序规则。
	Legacy *bool `json:"Legacy,omitnil,omitempty" name:"Legacy"`

	// 请求阶段规则列表。最多 32 条。规则位置只允许 req-body 或 req-query。
	RequestRules []*AIGWLLMParamRewriteRuleV2 `json:"RequestRules,omitnil,omitempty" name:"RequestRules"`

	// 响应阶段规则列表。最多 32 条。规则位置只允许 resp-body。非空数组按元素改写，空数组保持为空数组，空对象可以写入子字段。
	ResponseRules []*AIGWLLMParamRewriteRuleV2 `json:"ResponseRules,omitnil,omitempty" name:"ResponseRules"`
}

type AIGWLLMParamRewriteRuleV2 struct {
	// 规则 ID。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// 位置。规则取值：
	// - req-body：请求 Body
	// - req-query：请求 Query
	// - resp-body：响应 Body
	// 条件还可以取 req-header、resp-header。请求阶段只能使用请求侧位置，响应阶段只能使用响应侧位置。Header 键名不区分大小写。
	Location *string `json:"Location,omitnil,omitempty" name:"Location"`

	// 匹配条件列表。最多 5 条，全部满足才执行。条件按改写前的原始内容判断。
	Conditions []*AIGWLLMParamRewriteCondition `json:"Conditions,omitnil,omitempty" name:"Conditions"`

	// 动作列表。按数组顺序执行，后一条可以看到前一条的写入结果。
	Actions []*AIGWLLMParamRewriteAction `json:"Actions,omitnil,omitempty" name:"Actions"`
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

type AIGWLLMResourceDimension struct {
	// <p>维度Key</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>维度值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
}

type AIGWLLMTokenUsageItem struct {
	// <p>消费者Id</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>消费者名称</p>
	ConsumerName *string `json:"ConsumerName,omitnil,omitempty" name:"ConsumerName"`

	// <p>消费者当前直接所属组列表。网关版本不低于 3.9.8 时，从 Kong CP 当前目录补齐全部直接所属组的 ID、名称和 ConsumerGroupPath，不按 IsPrimary 筛选；无所属组为 []。更早版本保留原消费者组信息且省略路径。</p>
	ConsumerGroups []*AIGWConsumerGroupBrief `json:"ConsumerGroups,omitnil,omitempty" name:"ConsumerGroups"`

	// <p>模型服务Id</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>模型服务名称</p>
	ModelServiceName *string `json:"ModelServiceName,omitnil,omitempty" name:"ModelServiceName"`

	// <p>输入Token数（包含缓存命中Token数）</p>
	InputTokens *int64 `json:"InputTokens,omitnil,omitempty" name:"InputTokens"`

	// <p>命中缓存输入Token数</p>
	CacheReadInputTokens *int64 `json:"CacheReadInputTokens,omitnil,omitempty" name:"CacheReadInputTokens"`

	// <p>输出Token数</p>
	OutputTokens *int64 `json:"OutputTokens,omitnil,omitempty" name:"OutputTokens"`

	// <p>消耗总Token数</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// <p>请求总数</p>
	RequestCount *int64 `json:"RequestCount,omitnil,omitempty" name:"RequestCount"`

	// <p>花费成本</p>
	Cost *string `json:"Cost,omitnil,omitempty" name:"Cost"`

	// <p>成本货币单位</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul><p>当前仅支持CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>按 Dimension 聚合的维度键值；未指定 Dimension 时不返回此字段。</p><p>Key 顺序：</p><ul><li>SecretKey：SecretKeyId、SecretKeyName</li><li>Model：ModelName</li><li>ModelAPI：ModelAPIId、ModelAPIName</li><li>ModelService：ModelServiceId、ModelServiceName</li><li>Consumer：ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName、ConsumerGroupPath</li><li>ConsumerGroup 组行：ConsumerGroupId、ConsumerGroupName、MemberCount、ConsumerGroupPath</li></ul><p>3.9.8 起，消费者行的 ConsumerGroupId、ConsumerGroupName、ConsumerGroupPath 数组按同一下标对应，表示当前全部直接所属组，不按 IsPrimary 筛选；无所属组为 []。组行的 MemberCount 是当前节点及下属存在且未软删消费者的去重人数，不是历史活跃人数；人数已知为零时为 ["0"]，未知为 []。路径来自 Kong CP 当前目录，多父节点使用确定性展示路径；元数据缺失时名称回退 ID，路径为 []。更早版本保留原字段，省略 ConsumerGroupPath。</p><p>User 维度通过 UserId 返回终端用户 ID。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DimensionList []*AIGWLLMResourceDimension `json:"DimensionList,omitnil,omitempty" name:"DimensionList"`

	// <p>终端用户 ID，未识别时返回 Unknown。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWLLMTokenUsageListResult struct {
	// <p>网关版本不低于 3.9.8 且 Dimension=ConsumerGroup 时，未指定节点筛选则列出 Kong CP 当前目录的全部真实节点，包含同步、自定义、禁用及保留中的软删节点，排除合成展示节点。按当前名称、节点 UUID 升序，先分页节点再查询历史指标；无调用节点仍返回，Token 与请求数补零。节点指标包含历史下属，同一请求可计入多个组行，不能逐行相加作为网关总量。</p>
	DataList []*AIGWLLMTokenUsageItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>筛选后的结果总数。新版 ConsumerGroup 查询为候选节点总数，包含无调用节点，不受 Limit / Offset 影响。</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>组织归属是否不完整。网关版本不低于 3.9.8，使用 ConsumerGroup 维度或 ConsumerGroupId / ConsumerGroupName 筛选时返回，其余请求省略。true 表示时间及业务筛选范围内存在组归属未知的日志；检查不受组筛选条件遮蔽，空结果也执行检查。组范围统计仅计入可归因日志。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OrgAttributionIncomplete *bool `json:"OrgAttributionIncomplete,omitnil,omitempty" name:"OrgAttributionIncomplete"`
}

type AIGWLLMTokenUsageStatisticsResult struct {
	// <p>查询时间范围内请求总数</p>
	TotalRequestCount *int64 `json:"TotalRequestCount,omitnil,omitempty" name:"TotalRequestCount"`

	// <p>查询时间范围内总输入Token数（包含命中缓存的Token数）</p>
	TotalInputTokens *int64 `json:"TotalInputTokens,omitnil,omitempty" name:"TotalInputTokens"`

	// <p>查询时间范围内总输出Token数</p>
	TotalOutputTokens *int64 `json:"TotalOutputTokens,omitnil,omitempty" name:"TotalOutputTokens"`

	// <p>查询时间范围内总命中缓存输入Token数</p>
	TotalCachedReadInputTokens *int64 `json:"TotalCachedReadInputTokens,omitnil,omitempty" name:"TotalCachedReadInputTokens"`

	// <p>查询时间范围内总成本</p>
	TotalCost *string `json:"TotalCost,omitnil,omitempty" name:"TotalCost"`

	// <p>成本货币单位</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>未传 Dimension 时返回原消费者排行；传入 Dimension 时为 []。ConsumerGroup 汇总不逐组拆分。</p>
	TopConsumers []*AIGWTopConsumersItem `json:"TopConsumers,omitnil,omitempty" name:"TopConsumers"`

	// <p>查询时间范围内原始 total_tokens 累计</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`

	// <p>组织归属是否不完整。网关版本不低于 3.9.8，使用 ConsumerGroup 维度或 ConsumerGroupId / ConsumerGroupName 筛选时返回，其余请求省略。true 表示时间及业务筛选范围内存在组归属未知的日志；检查不受组筛选条件遮蔽，空结果也执行检查。组范围统计仅计入可归因日志。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	OrgAttributionIncomplete *bool `json:"OrgAttributionIncomplete,omitnil,omitempty" name:"OrgAttributionIncomplete"`
}

type AIGWLatencyPriorityConfig struct {
	// <p>路由规则列表</p>
	Rules []*AIGWLatencyPriorityRouteRule `json:"Rules,omitnil,omitempty" name:"Rules"`

	// <p>延迟指标</p><p>枚举值：</p><ul><li>LLMLatency： LLM 延迟</li><li>NetworkLatency： 网络延迟</li></ul>
	LatencyMetric *string `json:"LatencyMetric,omitnil,omitempty" name:"LatencyMetric"`

	// <p>路由策略</p><p>枚举值：</p><ul><li>FastMode： 快速模式</li><li>BalanceMode： 均衡模式</li></ul>
	RouteMode *string `json:"RouteMode,omitnil,omitempty" name:"RouteMode"`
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

type AIGWMAGDetail struct {
	// <p>MAG 基础信息</p>
	MagInfo *AIGWMAGInfo `json:"MagInfo,omitnil,omitempty" name:"MagInfo"`

	// <p>引用该 MAG 的消费者组 ID 列表</p>
	ReferencedByConsumerGroups []*string `json:"ReferencedByConsumerGroups,omitnil,omitempty" name:"ReferencedByConsumerGroups"`
}

type AIGWMAGInfo struct {
	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MAG描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型列表</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>包含的模型数量</p>
	ModelCount *uint64 `json:"ModelCount,omitnil,omitempty" name:"ModelCount"`

	// <p>被引用的授权记录数</p>
	ReferencedByCount *uint64 `json:"ReferencedByCount,omitnil,omitempty" name:"ReferencedByCount"`

	// <p>创建时间</p>
	CreatedAt *string `json:"CreatedAt,omitnil,omitempty" name:"CreatedAt"`

	// <p>修改时间</p>
	UpdatedAt *string `json:"UpdatedAt,omitnil,omitempty" name:"UpdatedAt"`

	// <p>模型 + 供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type AIGWMAGList struct {
	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>MAG列表</p>
	MagList []*AIGWMAGInfo `json:"MagList,omitnil,omitempty" name:"MagList"`
}

type AIGWMCPRoute struct {
	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>路由表达式</p>
	Expression *string `json:"Expression,omitnil,omitempty" name:"Expression"`

	// <p>Header匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>是否为默认路由</p><p>枚举值：</p><ul><li>true： 是</li><li>false： 否</li></ul>
	IsDefault *bool `json:"IsDefault,omitnil,omitempty" name:"IsDefault"`

	// <p>http path</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>路由路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>路径匹配方式</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>优先级</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`

	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>启用/禁用状态</p><p>枚举值：</p><ul><li>Enabled： 启用</li><li>Disabled： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>路由描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type AIGWMCPRouteCheckResult struct {
	// <p>冲突路由ID</p>
	ConflictRouteId *string `json:"ConflictRouteId,omitnil,omitempty" name:"ConflictRouteId"`

	// <p>是否冲突</p><p>枚举值：</p><ul><li>true： 冲突</li><li>false： 未冲突</li></ul>
	IsConflict *bool `json:"IsConflict,omitnil,omitempty" name:"IsConflict"`

	// <p>冲突原因</p>
	Reason *string `json:"Reason,omitnil,omitempty" name:"Reason"`
}

type AIGWMCPRouteListResult struct {
	// <p>路由列表</p>
	DataList []*AIGWMCPRoute `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPServer struct {
	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP Server名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MCP Server类型，取值：MCP/Rest2MCP</p>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>协议类型，取值: StreamableHttp</p>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>后端类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Registry： 普通注册中心</li><li>HostIP： 域名或ip</li><li>VirtualMCPServer： 虚拟MCPServer</li><li>DNS： 私有域名</li><li>Kubernetes： Kubernetes服务</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP提供给客户端的Endpoint</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>注册中心来源信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpstreamInfo *AIGWMCPUpstreamInfoDetail `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>会话配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>超时时间，单位ms</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>失败重试次数</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>运行状态</p><p>枚举值：</p><ul><li>Online： 在线</li><li>Offline： 离线</li><li>Error： 错误</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>Tool分组内工具数量限制</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`

	// <p>Tool分组内工具命名冲突策略</p><p>枚举值：</p><ul><li>AutoPrefix： 自动前缀</li><li>Reject： 拒绝</li></ul>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP 市场发布状态</p><p>枚举值：</p><ul><li>None： 未发布</li><li>Published： 已发布</li></ul>
	MarketStatus *string `json:"MarketStatus,omitnil,omitempty" name:"MarketStatus"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>日志采集配置</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>服务级参数重写规则</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>网关验签配置</p>
	GatewayVerifyConfig *AIGWGatewayVerifyConfig `json:"GatewayVerifyConfig,omitnil,omitempty" name:"GatewayVerifyConfig"`

	// <p>Rest2MCP类型的服务，响应格式</p><p>枚举值：</p><ul><li>application/json： json格式</li><li>text/event-stream： 流式传输</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>数据库映射配置</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type AIGWMCPServerACLResult struct {
	// <p>黑白名单鉴权类型</p><p>枚举值：</p><ul><li>None： 不鉴权</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>关联的消费者ID列表</p>
	ACLConsumers []*AIGWACLSubject `json:"ACLConsumers,omitnil,omitempty" name:"ACLConsumers"`

	// <p>关联的消费者组ID列表</p>
	ACLConsumerGroups []*AIGWACLSubject `json:"ACLConsumerGroups,omitnil,omitempty" name:"ACLConsumerGroups"`

	// <p>认证类型</p><p>枚举值：</p><ul><li>None： 无认证</li><li>ApiKey： API Key认证</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`
}

type AIGWMCPServerAuthResult struct {
	// <p>MCP服务认证类型</p><p>枚举值：</p><ul><li>None： 无认证</li><li>ApiKey： API Key认证</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT认证配置</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth2认证配置</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC认证配置</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

type AIGWMCPServerList struct {
	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>mcp server 数据列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	DataList []*AIGWMCPServer `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type AIGWMCPServerParamRewriteConfig struct {
	// <p>是否开启服务级参数重写</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>服务级请求参数重写配置</p>
	Request *AIGWMCPServerRequestRewriteConfig `json:"Request,omitnil,omitempty" name:"Request"`
}

type AIGWMCPServerParamRewriteRule struct {
	// <p>操作方式</p>
	Operate *string `json:"Operate,omitnil,omitempty" name:"Operate"`

	// <p>键</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>值</p>
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type AIGWMCPServerRequestRewriteConfig struct {
	// <p>头部重写规则</p>
	Headers []*AIGWMCPServerParamRewriteRule `json:"Headers,omitnil,omitempty" name:"Headers"`
}

type AIGWMCPSessionConfig struct {
	// <p>会话存储类型</p><p>枚举值：</p><ul><li>memory： 内存</li><li>redis： redis</li></ul>
	SessionStorage *string `json:"SessionStorage,omitnil,omitempty" name:"SessionStorage"`

	// <p>Redis配置</p>
	RedisConfig *AIGWRedisConfig `json:"RedisConfig,omitnil,omitempty" name:"RedisConfig"`
}

type AIGWMCPToolACLItem struct {
	// <p>MCP工具ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP工具名称</p>
	ToolName *string `json:"ToolName,omitnil,omitempty" name:"ToolName"`

	// <p>MCP工具鉴权类型</p><p>枚举值：</p><ul><li>None： 继承server鉴权类型</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>关联的消费者ID列表</p>
	ACLConsumers []*AIGWACLSubject `json:"ACLConsumers,omitnil,omitempty" name:"ACLConsumers"`

	// <p>关联的消费者组ID列表</p>
	ACLConsumerGroups []*AIGWACLSubject `json:"ACLConsumerGroups,omitnil,omitempty" name:"ACLConsumerGroups"`
}

type AIGWMCPToolACLListResult struct {
	// <p>黑白名单鉴权类型</p><p>枚举值：</p><ul><li>None： 不鉴权</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>数据列表</p>
	DataList []*AIGWMCPToolACLItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>计数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPToolDBConfig struct {
	// <p>参数化 SQL 模板</p>
	SqlTemplate *string `json:"SqlTemplate,omitnil,omitempty" name:"SqlTemplate"`

	// <p>执行器参数定义</p>
	Params []*AIGWMCPToolDBParam `json:"Params,omitnil,omitempty" name:"Params"`

	// <p>从模板反解出的库名</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>从模板反解出的表名</p>
	Table *string `json:"Table,omitnil,omitempty" name:"Table"`
}

type AIGWMCPToolDBParam struct {
	// <p>参数名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>参数数据类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>参数槽位类型</p>
	Slot *string `json:"Slot,omitnil,omitempty" name:"Slot"`

	// <p>占位符顺序</p>
	Ordinal *int64 `json:"Ordinal,omitnil,omitempty" name:"Ordinal"`

	// <p>limit 槽位的默认值</p>
	Default *int64 `json:"Default,omitnil,omitempty" name:"Default"`
}

type AIGWMCPToolVersion struct {
	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>创建者</p>
	Creator *string `json:"Creator,omitnil,omitempty" name:"Creator"`

	// <p>是否生效</p>
	IsActive *bool `json:"IsActive,omitnil,omitempty" name:"IsActive"`

	// <p>总参数</p>
	TotalParam *uint64 `json:"TotalParam,omitnil,omitempty" name:"TotalParam"`

	// <p>版本号</p>
	Version *string `json:"Version,omitnil,omitempty" name:"Version"`
}

type AIGWMCPToolVersionList struct {
	// <p>mcp. tool 版本详情</p>
	MCPToolVersions []*AIGWMCPToolVersion `json:"MCPToolVersions,omitnil,omitempty" name:"MCPToolVersions"`

	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWMCPUpstreamInfo struct {
	// <p>注册中心来源ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>MCP服务 id</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>协议，UpstreamType是Registry 时必传</p><ul><li>http</li><li>https</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>域名或ip</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>服务 id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>服务分组</p>
	ServiceGroup *string `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// <p>mcp endpoint</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>message端点路径，SSE协议时配置</p>
	MessageEndpoint *string `json:"MessageEndpoint,omitnil,omitempty" name:"MessageEndpoint"`

	// <p>TLS认证配置</p>
	TLSConfig *AIGWUpstreamTLSConfig `json:"TLSConfig,omitnil,omitempty" name:"TLSConfig"`
}

type AIGWMCPUpstreamInfoDetail struct {
	// <p>注册中心来源ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>注册中心来源名称, 入参不传，用于返回</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>服务 id</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>协议，UpstreamType是Registry 时必传</p><ul><li>http</li><li>https</li></ul>
	Protocol *string `json:"Protocol,omitnil,omitempty" name:"Protocol"`

	// <p>域名或ip</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *uint64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>服务 id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>服务名字</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>服务分组</p>
	ServiceGroup *string `json:"ServiceGroup,omitnil,omitempty" name:"ServiceGroup"`

	// <p>mcp endpoint</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>SSE message路径</p>
	MessageEndpoint *string `json:"MessageEndpoint,omitnil,omitempty" name:"MessageEndpoint"`

	// <p>TLS配置</p>
	TLSConfig *AIGWUpstreamTLSConfig `json:"TLSConfig,omitnil,omitempty" name:"TLSConfig"`
}

type AIGWModelNameRoute struct {
	// <p>模型名称和别名列表；对象存在即启用</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`
}

type AIGWModelPriceDefaultPrice struct {
	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型缓存命中输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`
}

type AIGWModelPriceTimePeriodItem struct {
	// <p>时段序号，取值范围 1～10；在同一 <code>TimePeriods</code> 数组内必须从 1 连续编号。</p><p>取值范围：[1, 10]</p>
	PeriodIndex *uint64 `json:"PeriodIndex,omitnil,omitempty" name:"PeriodIndex"`

	// <p>计费时段展示名称，允许不同时段使用相同名称。</p>
	PeriodName *string `json:"PeriodName,omitnil,omitempty" name:"PeriodName"`

	// <p>适用日：<code>Everyday</code>（每天）、<code>Weekday</code>（周一至周五）或 <code>Weekend</code>（周六、周日）。按请求时间戳和实例时区判定。</p><p>枚举值：</p><ul><li>Everyday： 每天</li><li>Weekday： 工作日</li><li>Weekend： 周末</li></ul>
	ApplicableDay *string `json:"ApplicableDay,omitnil,omitempty" name:"ApplicableDay"`

	// <p>网关实例所在时区的开始时间，严格使用 <code>HH:MM</code> 格式，取值范围 <code>00:00</code>～<code>23:59</code>，包含该边界。</p><p>参数格式：HH:MM</p>
	StartTime *string `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>网关实例所在时区的结束时间，严格使用 <code>HH:MM</code> 格式，取值范围 <code>00:00</code>～<code>23:59</code>，不包含该边界；<code>00:00</code>～<code>00:00</code> 表示全天，其他相同起止时间非法，早于开始时间表示跨零点。</p><p>参数格式：HH:MM</p>
	EndTime *string `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>缓存命中模型输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`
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

type AIGWModifyAIQuotaResult struct {
	// <p>修改是否成功</p><p>枚举值：</p><ul><li>true： 修改成功</li><li>false： 修改失败</li></ul>
	Success *bool `json:"Success,omitnil,omitempty" name:"Success"`

	// <p>Source字段是否发生修改</p><p>枚举值：</p><ul><li>true： Source字段发生修改</li><li>false： Source字段未发生修改</li></ul><p>ConsumerGroup 规则始终返回 false。</p>
	SourceChanged *bool `json:"SourceChanged,omitnil,omitempty" name:"SourceChanged"`
}

type AIGWModifyAIServiceSourceResult struct {
	// <p>数据库探测信息</p>
	Probe *AIGWAISourceProbeInfo `json:"Probe,omitnil,omitempty" name:"Probe"`
}

type AIGWOAuthAuthPluginConfig struct {
	// <p>取token的头部名称</p>
	HeaderNames []*string `json:"HeaderNames,omitnil,omitempty" name:"HeaderNames"`

	// <p>过期时间</p>
	TokenExpiration *int64 `json:"TokenExpiration,omitnil,omitempty" name:"TokenExpiration"`

	// <p>授权范围</p>
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`

	// <p>是否强制判断授权范围</p>
	MandatoryScope *bool `json:"MandatoryScope,omitnil,omitempty" name:"MandatoryScope"`
}

type AIGWOAuthCredentialConfig struct {
	// <p>OAuth2 client_id</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>OAuth2 client_secret</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`

	// <p>OAuth2 授权回调地址</p>
	RedirectURIs *string `json:"RedirectURIs,omitnil,omitempty" name:"RedirectURIs"`
}

type AIGWOIDCAuthPluginConfig struct {
	// <p>目标受众</p>
	Audience *string `json:"Audience,omitnil,omitempty" name:"Audience"`

	// <p>是否BearerOnly</p><p>目前只能为true</p>
	BearerOnly *bool `json:"BearerOnly,omitnil,omitempty" name:"BearerOnly"`

	// <p>授权范围</p>
	Scopes []*string `json:"Scopes,omitnil,omitempty" name:"Scopes"`

	// <p>消费者标识</p>
	ConsumerClaim *string `json:"ConsumerClaim,omitnil,omitempty" name:"ConsumerClaim"`

	// <p>认证域</p>
	Realm *string `json:"Realm,omitnil,omitempty" name:"Realm"`

	// <p>超时时间</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>令牌端点认证方法</p><p>枚举值：</p><ul><li>client_secret_post： client_secret_post</li><li>client_secret_basic： client_secret_basic</li><li>private_key_jwt： private_key_jwt</li></ul>
	TokenEndpointAuthMethod *string `json:"TokenEndpointAuthMethod,omitnil,omitempty" name:"TokenEndpointAuthMethod"`

	// <p>令牌内省端点</p>
	IntrospectionEndpoint *string `json:"IntrospectionEndpoint,omitnil,omitempty" name:"IntrospectionEndpoint"`

	// <p>令牌内省端点认证方法</p><p>枚举值：</p><ul><li>client_secret_basic： client_secret_basic</li><li>client_secret_post： client_secret_post</li></ul>
	IntrospectionEndpointAuthMethod *string `json:"IntrospectionEndpointAuthMethod,omitnil,omitempty" name:"IntrospectionEndpointAuthMethod"`

	// <p>签发者地址</p>
	IssuerURL *string `json:"IssuerURL,omitnil,omitempty" name:"IssuerURL"`

	// <p>客户端 ID</p>
	ClientId *string `json:"ClientId,omitnil,omitempty" name:"ClientId"`

	// <p>客户端密钥</p>
	ClientSecret *string `json:"ClientSecret,omitnil,omitempty" name:"ClientSecret"`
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

type AIGWOfficialModelPriceItem struct {
	// <p>单价类型</p><p>枚举值：</p><ul><li>Fixed： 固定价</li><li>Tiered： 阶梯价</li></ul>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>单价计量单位</p><p>枚举值：</p><ul><li>Per1KTokens： 每1千Tokens</li><li>Per1MTokens： 每1百万Tokens</li></ul>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>货币单位</p><p>枚举值：</p><ul><li>CNY： 人民币元</li></ul><p>当前仅支持CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>缓存命中模型输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>阶梯价配置</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>分时段计费单价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计价未命中任何时段时使用的默认价格</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`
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

type AIGWQuota struct {
	// <p>Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源 id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名字</p><p>如消费者名字</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： 总 token</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期单位</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>创建时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>配额类型，手动配额还是默认配额</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入限额</p><p>枚举值：</p><ul><li>Full： 全量计入</li><li>Exclude： 不计入网关缓存命中部分</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>超限比例</p><p>Consumer 的超量百分比，指定模型服务配额默认为0；ConsumerGroup 固定为 0。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>设置超限</p><p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用，指定模型服务的配额必须为false；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>Consumer粒度某资源对象的配额范围，支持：全部模型服务（all）、指定模型服务（specified）</p><p>枚举值：</p><ul><li>All： 全部</li><li>Specified： 指定</li></ul><p>默认值：All</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Consumer粒度配额的资源类型，如“模型服务”</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Consumer粒度配额若支持指定子资源配额，则该项为子资源配额个数</p>
	SubResourceCount *int64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>消费者组完整层级路径。仅 ResourceType=ConsumerGroup 返回，未知时为空字符串；Consumer 行省略。</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>消费者组是否有效。仅 ResourceType=ConsumerGroup 返回；组不存在或非 active 时为 false。与配额规则 Enabled 区分，字段省略与 false 含义不同。</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>兼容用量字段。Cost 为向下取整的整数元；TotalToken 单位为 token；RequestCount 单位为次。精确显示优先使用 UsedExact。</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>精确使用量。Cost 单位为元，保留 1e-7 元精度；TotalToken 单位为 token；RequestCount 单位为次。旧版插件不提供精确值时省略，调用方可回退使用 Used；该值已换算为业务单位，不要再除以 ValueScale。</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>使用率</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>预警级别</p><p>枚举值：</p><ul><li>Normal： 正常</li><li>Warning： 预警</li><li>NearLimit： 临近超限</li><li>Exceeded： 超限</li></ul> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>关联消费者密钥数量。ConsumerGroup 规则固定为 0。</p>
	SecretKeyCount *int64 `json:"SecretKeyCount,omitnil,omitempty" name:"SecretKeyCount"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月末结转额度上限，QuotaCarryOverEnabled=true 时必填，需 &gt;0 且 ≤ QuotaLimit；QuotaCarryOverEnabled=false 时忽略该字段</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>本期结转转入额度，未开启/本期无转入/维度不支持结转时为 0</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>本期有效额度，= QuotaLimit + QuotaCarryInAmount（AllowOverage 场景叠加超支百分比）。未开启结转时 EffectiveLimit 退化为现状逻辑下的有效硬上限，不受影响</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`

	// <p>用户配额的用量状态。Available 表示指定用户的用量可读，Unavailable 表示暂时无法读取，NotApplicable 表示每个用户模板没有单一用量。仅用户配额返回。</p>
	UsageStatus *string `json:"UsageStatus,omitnil,omitempty" name:"UsageStatus"`

	// <p>用户范围。Each 表示每个用户独立计量，Specified 表示指定用户。仅用户配额返回。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>规范化后的用户 ID，区分大小写。仅指定用户配额返回。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWQuotaAlarmStatistics struct {
	// <p>超限个数</p>
	ExceededCount *int64 `json:"ExceededCount,omitnil,omitempty" name:"ExceededCount"`

	// <p>临近限制个数</p>
	NearLimitCount *int64 `json:"NearLimitCount,omitnil,omitempty" name:"NearLimitCount"`

	// <p>预警个数</p>
	WarningCount *int64 `json:"WarningCount,omitnil,omitempty" name:"WarningCount"`

	// <p>预警总数</p>
	TotalAlarmCount *int64 `json:"TotalAlarmCount,omitnil,omitempty" name:"TotalAlarmCount"`
}

type AIGWQuotaDetail struct {
	// <p>id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名字</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： token总数</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额单位</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>配额</p><p>如果是成本则数值单位是分，如 1000 表示 10.00 元</p>
	QuotaLimit *int64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>用量</p>
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>使用率</p>
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>预警级别</p><p>枚举值：</p><ul><li>Normal： 正常</li><li>Warning： 预警</li><li>NearLimit： 临近超限</li><li>Exceeded： 超限</li></ul>
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>配额规则来源</p><p>枚举值：</p><ul><li>Manual： 手动配置</li><li>Default： 默认配额</li></ul>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>创建时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>缓存是否计入限额</p><p>枚举值：</p><ul><li>Full： 全量计入</li><li>Exclude： 不计入网关缓存命中部分</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>是否超限</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>超限比例</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>精确使用量。Cost 单位为元，保留 1e-7 元精度；TotalToken 单位为 token；RequestCount 单位为次。旧版插件不提供精确值时省略，调用方可回退使用 Used；该值已换算为业务单位，不要再除以 ValueScale。</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>消费者组完整层级路径。仅 ResourceType=ConsumerGroup 返回，未知时为空字符串；Consumer 行省略。</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>消费者组是否有效。仅 ResourceType=ConsumerGroup 返回；组不存在或非 active 时为 false。与配额规则 Enabled 区分，字段省略与 false 含义不同。</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>配额规则中，某资源对象的指定子资源配额信息。如资源对象“模型服务”的“指定模型服务”的配额信息。</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月末结转额度上限，QuotaCarryOverEnabled=true 时必填，需 &gt;0 且 ≤ QuotaLimit；QuotaCarryOverEnabled=false 时忽略该字段</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>本期结转转入额度，未开启/本期无转入/维度不支持结转时为 0</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>本期有效额度，= QuotaLimit + QuotaCarryInAmount（AllowOverage 场景叠加超支百分比）。未开启结转时 EffectiveLimit 退化为现状逻辑下的有效硬上限，不受影响</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`

	// <p>Consumer粒度某资源对象的配额范围，支持：全部模型服务（all）、指定模型服务（specified）</p><p>枚举值：</p><ul><li>All： 全部</li><li>Specified： 指定</li></ul><p>默认值：All</p><p>用户配额中，Scope 表示模型范围，UserScope 表示用户范围。</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Consumer粒度配额的资源类型，如“模型服务”</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Consumer粒度配额若支持指定子资源配额，则该项为子资源配额个数</p>
	SubResourceCount *int64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>用户配额的用量状态。Available 表示指定用户的用量可读，Unavailable 表示暂时无法读取，NotApplicable 表示每个用户模板没有单一用量。仅用户配额返回。</p>
	UsageStatus *string `json:"UsageStatus,omitnil,omitempty" name:"UsageStatus"`

	// <p>用户范围。Each 表示每个用户独立计量，Specified 表示指定用户。仅用户配额返回。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>规范化后的用户 ID，区分大小写。仅指定用户配额返回。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type AIGWQuotaList struct {
	// <p>总数</p>
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`

	// <p>配额列表</p>
	DataList []*AIGWQuota `json:"DataList,omitnil,omitempty" name:"DataList"`
}

type AIGWQuotaRelationListItem struct {
	// <p>Id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>资源类型：Consumer（消费者）或 ConsumerGroup（消费者组 / 组织节点）。</p>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源 ID。Consumer 传消费者 ID；ConsumerGroup 传组织视图中的消费者组 UUID，与 ConsumerGroupId 相同，不使用旧 cg-* ID、组织外部 ID或 Kong 内部消费者组 UUID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源名字</p><p>如消费者名字</p>
	ResourceName *string `json:"ResourceName,omitnil,omitempty" name:"ResourceName"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： 总 token</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期：Day（日）、Week（周）、Month（月）、Year（年）、Unlimit（不按周期重置，不表示额度无限）。</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>Consumer粒度某资源对象的配额范围，支持：全部模型服务（all）、指定模型服务（specified）</p><p>枚举值：</p><ul><li>All： 全部</li><li>Specified： 指定模型服务</li></ul><p>默认值：All</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Consumer粒度配额的资源类型，如“模型服务” </p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Consumer粒度配额若支持指定子资源配额，则该项为子资源配额个数</p>
	SubResourceCount *uint64 `json:"SubResourceCount,omitnil,omitempty" name:"SubResourceCount"`

	// <p>创建时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：YYYY-MM-DD hh:mm:ss</p>
	ModifyTime *string `json:"ModifyTime,omitnil,omitempty" name:"ModifyTime"`

	// <p>规则来源：Manual（手动）、Default（消费者默认规则）、DefaultPolicy（默认策略模板）。ConsumerGroup 本期仅支持 Manual。</p>
	Source *string `json:"Source,omitnil,omitempty" name:"Source"`

	// <p>超限行为：Consumer 支持 Reject（拒绝请求）或 AllowOverage（允许超支）；ConsumerGroup 仅支持 Reject。</p>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入限额</p><p>枚举值：</p><ul><li>Full： 全量计入</li><li>Exclude： 不计入网关缓存命中部分</li></ul>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Consumer 的超量百分比；ConsumerGroup 固定为 0。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>消费者组完整层级路径。仅 ResourceType=ConsumerGroup 返回，未知时为空字符串；Consumer 行省略。</p>
	ConsumerGroupPath *string `json:"ConsumerGroupPath,omitnil,omitempty" name:"ConsumerGroupPath"`

	// <p>消费者组是否有效。仅 ResourceType=ConsumerGroup 返回；组不存在或非 active 时为 false。与配额规则 Enabled 区分，字段省略与 false 含义不同。</p>
	ConsumerGroupActive *bool `json:"ConsumerGroupActive,omitnil,omitempty" name:"ConsumerGroupActive"`

	// <p>兼容用量字段。Cost 为向下取整的整数元；TotalToken 单位为 token；RequestCount 单位为次。精确显示优先使用 UsedExact。</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	Used *int64 `json:"Used,omitnil,omitempty" name:"Used"`

	// <p>精确使用量。Cost 单位为元，保留 1e-7 元精度；TotalToken 单位为 token；RequestCount 单位为次。旧版插件不提供精确值时省略，调用方可回退使用 Used；该值已换算为业务单位，不要再除以 ValueScale。</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	// 注意：此字段可能返回 null，表示取不到有效值。
	UsedExact *float64 `json:"UsedExact,omitnil,omitempty" name:"UsedExact"`

	// <p>使用率</p> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	UsageRate *float64 `json:"UsageRate,omitnil,omitempty" name:"UsageRate"`

	// <p>预警级别</p><p>枚举值：</p><ul><li>Normal： 正常</li><li>Warning： 预警</li><li>NearLimit： 临近超限</li><li>Exceeded： 超限</li></ul> 仅支持用量查询的实际规则返回；旧 Consumer 网关和 DefaultPolicy 模板可省略。
	AlarmLevel *string `json:"AlarmLevel,omitnil,omitempty" name:"AlarmLevel"`

	// <p>关联消费者密钥数量。ConsumerGroup 规则固定为 0。</p>
	SecretKeyCount *int64 `json:"SecretKeyCount,omitnil,omitempty" name:"SecretKeyCount"`

	// <p>规则所属资源与当前组的关系：Self、Ancestor、Descendant、DirectConsumer。</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>确定性组织路径中的目录层级，不是相对当前组的距离。直属消费者取当前组层级。</p>
	Depth *int64 `json:"Depth,omitnil,omitempty" name:"Depth"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月末结转额度上限，QuotaCarryOverEnabled=true 时必填，需 &gt;0 且 ≤ QuotaLimit；QuotaCarryOverEnabled=false 时忽略该字段</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>本期结转转入额度，未开启/本期无转入/维度不支持结转时为 0</p>
	QuotaCarryInAmount *uint64 `json:"QuotaCarryInAmount,omitnil,omitempty" name:"QuotaCarryInAmount"`

	// <p>本期有效额度，= QuotaLimit + QuotaCarryInAmount（AllowOverage 场景叠加超支百分比）。未开启结转时 EffectiveLimit 退化为现状逻辑下的有效硬上限，不受影响</p>
	EffectiveLimit *uint64 `json:"EffectiveLimit,omitnil,omitempty" name:"EffectiveLimit"`
}

type AIGWQuotaSubItem struct {
	// <p>子资源 ID（如：模型服务 ID）</p>
	SubResourceId *string `json:"SubResourceId,omitnil,omitempty" name:"SubResourceId"`

	// <p>该子资源独立配额上限，必须 &gt; 0；单位与 QuotaType 对齐（Cost=元 TotalToken=tokens RequestCount=次）</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`
}

type AIGWRedisConfig struct {
	// <p>Host</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>用户名</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>Redis配置ID</p>
	RedisConfigId *string `json:"RedisConfigId,omitnil,omitempty" name:"RedisConfigId"`

	// <p>Redis部署类型，如standalone（单机）、cluster（集群）</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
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

type AIGWSemanticCacheConfig struct {
	// <p>开启语义缓存</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>语义相似度</p>
	SimilarityThreshold *float64 `json:"SimilarityThreshold,omitnil,omitempty" name:"SimilarityThreshold"`

	// <p>最大token距离</p>
	MaxTokenDistance *int64 `json:"MaxTokenDistance,omitnil,omitempty" name:"MaxTokenDistance"`

	// <p>缓存超时时间</p><p>单位：秒</p>
	TTL *int64 `json:"TTL,omitnil,omitempty" name:"TTL"`

	// <p>vdb 配置</p>
	VDBConfig *AIGWVDBConfig `json:"VDBConfig,omitnil,omitempty" name:"VDBConfig"`

	// <p>语义缓存配置类型</p><p>枚举值：</p><ul><li>ES： ES</li><li>VDB： VDB</li></ul>
	VectorStoreType *string `json:"VectorStoreType,omitnil,omitempty" name:"VectorStoreType"`

	// <p>ES 配置信息</p>
	ESConfig *AIGWESConfig `json:"ESConfig,omitnil,omitempty" name:"ESConfig"`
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

type AIGWToolGroup struct {
	// <p>MCP Tool分组的冲突处理策略</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP Tool分组的创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>MCP Tool分组的描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP Tool分组的展示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>MCP Tool的访问端点</p>
	MCPEndpoint *string `json:"MCPEndpoint,omitnil,omitempty" name:"MCPEndpoint"`

	// <p>MCP Tool分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MCP Tool分组的状态</p><p>枚举值：</p><ul><li>Online： 在线</li><li>Offline： 下线</li><li>Error： 健康检查失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>MCP Tool分组的工具数量上限</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`

	// <p>MCP Tool分组的修改时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`
}

type AIGWToolGroupToolListResult struct {
	// <p>MCP Tool分组内的Tool列表</p>
	DataList []*AIGWGroupToolItem `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>MCP Tool分组内的Tool数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type AIGWTopConsumersItem struct {
	// <p>消费者Id</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>消费者名称</p>
	ConsumerName *string `json:"ConsumerName,omitnil,omitempty" name:"ConsumerName"`

	// <p>该消费者花费的Token数</p>
	TotalTokens *int64 `json:"TotalTokens,omitnil,omitempty" name:"TotalTokens"`
}

type AIGWUpstreamTLSConfig struct {
	// <p>是否校验上游服务端证书</p><p>默认值：false</p>
	TLSVerify *bool `json:"TLSVerify,omitnil,omitempty" name:"TLSVerify"`

	// <p>客户端证书 ID（mTLS 用）</p>
	ClientCertId *string `json:"ClientCertId,omitnil,omitempty" name:"ClientCertId"`

	// <p>信任的 CA 证书 ID 列表</p>
	UpstreamCACertIds []*string `json:"UpstreamCACertIds,omitnil,omitempty" name:"UpstreamCACertIds"`
}

type AIGWVDBConfig struct {
	// <p>请求地址</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>API key</p>
	ApiKey *string `json:"ApiKey,omitnil,omitempty" name:"ApiKey"`

	// <p>vdb 数据库</p>
	Database *string `json:"Database,omitnil,omitempty" name:"Database"`

	// <p>vdb 账号</p>
	Account *string `json:"Account,omitnil,omitempty" name:"Account"`

	// <p>向量数据库类型</p><p>枚举值：</p><ul><li>ExternalVDB： 固定为外部VDB集群</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>VDB 引用ID</p>
	VDBConfigId *string `json:"VDBConfigId,omitnil,omitempty" name:"VDBConfigId"`

	// <p>VDB 引用配置名称</p>
	VDBConfigName *string `json:"VDBConfigName,omitnil,omitempty" name:"VDBConfigName"`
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

// Predefined struct for user
type AddAIGWAuthResourceToConsumerRequestParams struct {
	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID列表</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPSever： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>模型可用范围，与 ResourceIds 一一对应，长度必须一致</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

type AddAIGWAuthResourceToConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID列表</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPSever： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>模型可用范围，与 ResourceIds 一一对应，长度必须一致</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

func (r *AddAIGWAuthResourceToConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAIGWAuthResourceToConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerId")
	delete(f, "GatewayId")
	delete(f, "ResourceIds")
	delete(f, "ResourceType")
	delete(f, "ModelScopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAIGWAuthResourceToConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAIGWAuthResourceToConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAIGWAuthResourceToConsumerResponse struct {
	*tchttp.BaseResponse
	Response *AddAIGWAuthResourceToConsumerResponseParams `json:"Response"`
}

func (r *AddAIGWAuthResourceToConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAIGWAuthResourceToConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAIGWConsumerAuthToResourceRequestParams struct {
	// <p>消费者ID列表</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>AI网关模型可用范围</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

type AddAIGWConsumerAuthToResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>消费者ID列表</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>AI网关模型可用范围</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

func (r *AddAIGWConsumerAuthToResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAIGWConsumerAuthToResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerIds")
	delete(f, "GatewayId")
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	delete(f, "ModelScopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddAIGWConsumerAuthToResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddAIGWConsumerAuthToResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddAIGWConsumerAuthToResourceResponse struct {
	*tchttp.BaseResponse
	Response *AddAIGWConsumerAuthToResourceResponseParams `json:"Response"`
}

func (r *AddAIGWConsumerAuthToResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddAIGWConsumerAuthToResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayAuthResourceToConsumerGroupRequestParams struct {
	// <p>资源类型</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源id, 最多10个</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型：</p><ul><li>ModelAPI: 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>模型可用范围，与 ResourceIds 一一对应，长度必须一致</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

type AddCloudNativeAPIGatewayAuthResourceToConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>资源类型</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源id, 最多10个</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型：</p><ul><li>ModelAPI: 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>模型可用范围，与 ResourceIds 一一对应，长度必须一致</p>
	ModelScopes []*AIGWModelScope `json:"ModelScopes,omitnil,omitempty" name:"ModelScopes"`
}

func (r *AddCloudNativeAPIGatewayAuthResourceToConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayAuthResourceToConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroupId")
	delete(f, "GatewayId")
	delete(f, "ResourceIds")
	delete(f, "ResourceType")
	delete(f, "ModelScopes")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayAuthResourceToConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayAuthResourceToConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayAuthResourceToConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayAuthResourceToConsumerGroupResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayAuthResourceToConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayAuthResourceToConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayConsumerGroupAuthRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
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

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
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

// Predefined struct for user
type AddCloudNativeAPIGatewayToolsToMCPToolGroupRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>待导入的MCP Tool的ID</p>
	ToolIdList []*string `json:"ToolIdList,omitnil,omitempty" name:"ToolIdList"`
}

type AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>待导入的MCP Tool的ID</p>
	ToolIdList []*string `json:"ToolIdList,omitnil,omitempty" name:"ToolIdList"`
}

func (r *AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "ToolIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "AddCloudNativeAPIGatewayToolsToMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type AddCloudNativeAPIGatewayToolsToMCPToolGroupResponseParams struct {
	// <p>添加结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *AddCloudNativeAPIGatewayToolsToMCPToolGroupResponseParams `json:"Response"`
}

func (r *AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *AddCloudNativeAPIGatewayToolsToMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>是否开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>精确缓存配置</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>语义缓存配置</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>是否开启缓存隔离</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>缓存隔离维度</p><p>枚举值：</p><ul><li>Consumer：按消费者隔离</li><li>ConsumerGroup：按消费者组隔离</li></ul>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>只缓存成功的请求</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>缓存请求头</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`
}

type ApplyCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>是否开启</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>精确缓存配置</p>
	ExactCache *AIGWExactCacheConfig `json:"ExactCache,omitnil,omitempty" name:"ExactCache"`

	// <p>语义缓存配置</p>
	SemanticCache *AIGWSemanticCacheConfig `json:"SemanticCache,omitnil,omitempty" name:"SemanticCache"`

	// <p>是否开启缓存隔离</p>
	EnableCacheIsolation *bool `json:"EnableCacheIsolation,omitnil,omitempty" name:"EnableCacheIsolation"`

	// <p>缓存隔离维度</p><p>枚举值：</p><ul><li>Consumer：按消费者隔离</li><li>ConsumerGroup：按消费者组隔离</li></ul>
	CacheIsolationDimension *string `json:"CacheIsolationDimension,omitnil,omitempty" name:"CacheIsolationDimension"`

	// <p>只缓存成功的请求</p>
	CacheOnlySuccess *bool `json:"CacheOnlySuccess,omitnil,omitempty" name:"CacheOnlySuccess"`

	// <p>缓存请求头</p>
	CacheHeaderIndicator *bool `json:"CacheHeaderIndicator,omitnil,omitempty" name:"CacheHeaderIndicator"`
}

func (r *ApplyCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "Enable")
	delete(f, "ExactCache")
	delete(f, "SemanticCache")
	delete(f, "EnableCacheIsolation")
	delete(f, "CacheIsolationDimension")
	delete(f, "CacheOnlySuccess")
	delete(f, "CacheHeaderIndicator")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ApplyCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ApplyCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// <p>是否创建成功</p>
	Result *AIGWCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ApplyCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *ApplyCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *ApplyCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ApplyCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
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

// Predefined struct for user
type BindCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源类型
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源ID，当前最多支持一个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type BindCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源类型
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源ID，当前最多支持一个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *BindCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceIds")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "BindCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type BindCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// 结果
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type BindCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *BindCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *BindCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *BindCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

type CNAPIGwAIServiceSource struct {
	// <p>服务来源</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>服务ID</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>来源类型</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>来源产品</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>来源配置信息</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>创建时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>连接探测版本号</p>
	ProbeVersion *string `json:"ProbeVersion,omitnil,omitempty" name:"ProbeVersion"`
}

type CNAPIGwAIServiceSourceAuth struct {
	// <p>账号</p>
	Username *string `json:"Username,omitnil,omitempty" name:"Username"`

	// <p>密码</p>
	Password *string `json:"Password,omitnil,omitempty" name:"Password"`

	// <p>接入Token</p>
	AccessToken *string `json:"AccessToken,omitnil,omitempty" name:"AccessToken"`
}

type CNAPIGwAIServiceSourceInfo struct {
	// <p>服务来源实例id</p>
	InstanceId *string `json:"InstanceId,omitnil,omitempty" name:"InstanceId"`

	// <p>授权信息</p>
	Auth *CNAPIGwAIServiceSourceAuth `json:"Auth,omitnil,omitempty" name:"Auth"`

	// <p>地址列表</p>
	Addresses []*string `json:"Addresses,omitnil,omitempty" name:"Addresses"`

	// <p>地域</p>
	Region *string `json:"Region,omitnil,omitempty" name:"Region"`
}

type CNAPIGwAIServiceSourceList struct {
	// <p>MCP服务列表</p>
	DataList []*CNAPIGwAIServiceSource `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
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

type CNAPIGwMCPTool struct {
	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>方法</p><p>枚举值：</p><ul><li>GET： GET</li><li>POST： POST</li><li>PUT： PUT</li><li>DELETE： DELETE</li><li>PATCH： PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>报文格式</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>服务 id</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>参数</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>创建时间</p><p>参数格式：yyyy-MM-dd hh:mm:ss</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>更新时间</p><p>参数格式：yyyy-MM-dd hh:mm:ss</p>
	UpdateTime *string `json:"UpdateTime,omitnil,omitempty" name:"UpdateTime"`

	// <p>tool状态</p><p>枚举值：</p><ul><li>Enable： 启用</li><li>Disable： 禁用</li><li>Frozen： 冻结，配额不足冻结</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>当前版本号</p>
	CurrentVersion *string `json:"CurrentVersion,omitnil,omitempty" name:"CurrentVersion"`

	// <p>工具类型</p>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>数据库配置</p>
	DatabaseConfig *AIGWMCPToolDBConfig `json:"DatabaseConfig,omitnil,omitempty" name:"DatabaseConfig"`
}

type CNAPIGwMCPToolImportResult struct {
	// <p>导入失败的原因信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	FailedMessage *string `json:"FailedMessage,omitnil,omitempty" name:"FailedMessage"`

	// <p>请求方法</p>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>MCP Tool 名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MCP Tool的请求路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>导入结果</p><p>枚举值：</p><ul><li>Waiting： 等待导入</li><li>Success： 导入成功</li><li>Failed： 导入失败</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>虚拟MCP Server的Tool的完整后端地址</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpstreamUrl *string `json:"UpstreamUrl,omitnil,omitempty" name:"UpstreamUrl"`
}

type CNAPIGwMCPToolImportTaskResult struct {
	// <p>导入失败的数量</p>
	FailedCount *uint64 `json:"FailedCount,omitnil,omitempty" name:"FailedCount"`

	// <p>已处理导入Tool的总数</p>
	ProcessedCount *uint64 `json:"ProcessedCount,omitnil,omitempty" name:"ProcessedCount"`

	// <p>成功导入的Tool数量</p>
	SuccessCount *uint64 `json:"SuccessCount,omitnil,omitempty" name:"SuccessCount"`

	// <p>任务结束时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskEndTime *string `json:"TaskEndTime,omitnil,omitempty" name:"TaskEndTime"`

	// <p>任务ID</p>
	TaskId *string `json:"TaskId,omitnil,omitempty" name:"TaskId"`

	// <p>任务开始时间</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	TaskStartTime *string `json:"TaskStartTime,omitnil,omitempty" name:"TaskStartTime"`

	// <p>任务状态</p><p>枚举值：</p><ul><li>Running： 运行中</li><li>End： 结束</li></ul>
	TaskStatus *string `json:"TaskStatus,omitnil,omitempty" name:"TaskStatus"`

	// <p>导入结果详情</p>
	ToolsImportResult []*CNAPIGwMCPToolImportResult `json:"ToolsImportResult,omitnil,omitempty" name:"ToolsImportResult"`

	// <p>待导入Tools的总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwMCPToolList struct {
	// <p>MCPTool 列表</p>
	DataList []*CNAPIGwMCPTool `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>总数</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type CNAPIGwMCPToolParam struct {
	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>参数类型</p><p>枚举值：</p><ul><li>string： 字符串</li><li>number： 数字</li><li>boolean： 布尔</li><li>array： 数组</li><li>object： 对象</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`

	// <p>必填</p>
	Required *bool `json:"Required,omitnil,omitempty" name:"Required"`

	// <p>位置</p><p>枚举值：</p><ul><li>query： query</li><li>path： query</li><li>header： header</li><li>body： body</li></ul>
	Position *string `json:"Position,omitnil,omitempty" name:"Position"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>默认值</p>
	Default *string `json:"Default,omitnil,omitempty" name:"Default"`

	// <p>数组子项</p>
	Items *CNAPIGwMCPToolParam `json:"Items,omitnil,omitempty" name:"Items"`

	// <p>对象属性</p>
	Properties []*CNAPIGwMCPToolParam `json:"Properties,omitnil,omitempty" name:"Properties"`

	// <p>转发到后端的名称</p><p>不填则使用原始名称</p>
	BackendName *string `json:"BackendName,omitnil,omitempty" name:"BackendName"`
}

type CNAPIGwMCPToolPreview struct {
	// <p>MCP Tool入参的ContentType</p><p>枚举值：</p><ul><li>application/json： json格式</li><li>application/x-www-form-urlencoded： 表单格式</li></ul>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>MCP Tool的描述</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP Tool的参数</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>MCP Tool的请求方法</p>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>MCP Tool名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>MCP Tool的请求路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>MCP Tool的状态</p><p>枚举值：</p><ul><li>Valid： 可导入</li><li>Invalid： 不可导入</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>不可导入的原因</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	StatusMessage *string `json:"StatusMessage,omitnil,omitempty" name:"StatusMessage"`

	// <p>虚拟MCP Server的tools的完整url路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	UpstreamUrl *string `json:"UpstreamUrl,omitnil,omitempty" name:"UpstreamUrl"`
}

type CNAPIGwParseMCPToolsResult struct {
	// <p>MCP Tools列表</p>
	DataList []*CNAPIGwMCPToolPreview `json:"DataList,omitnil,omitempty" name:"DataList"`

	// <p>MCP tools的数量</p>
	TotalCount *uint64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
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

	// <p>OAuth2凭证配置</p>
	OAuthCredentialConfig *AIGWOAuthCredentialConfig `json:"OAuthCredentialConfig,omitnil,omitempty" name:"OAuthCredentialConfig"`

	// <p>OIDC凭证配置</p>
	OIDCCredentialConfig *AIGWOIDCCredentialConfig `json:"OIDCCredentialConfig,omitnil,omitempty" name:"OIDCCredentialConfig"`

	// <p>Agent 密钥类型</p>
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

	// <p>同步状态</p><p>枚举值：</p><ul><li>Fail： 失败</li><li>Success： 成功</li></ul>
	SyncStatus *string `json:"SyncStatus,omitnil,omitempty" name:"SyncStatus"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Public： 公共</li><li>Private： 私有</li><li>SourceDeleted： 资源删除</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>同步版本</p>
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

type CertificateInfo struct {
	// 唯一id
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayAIQuotaConflictRequestParams struct {
	// <p>实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li><li>ConsumerGroup： 消费者组 / 组织节点</li><li>ModelService： 模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： 总token</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li><li>Year： 年</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>资源 ID。Consumer 传消费者 ID；ResourceType=ConsumerGroup 时填写组织节点 UUID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>配额子资源类型</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li><li>MCPServer： MCP服务</li><li>MCPTool： MCP工具</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>仅 ResourceType=User 时必填。Each 为每个用户配置独立额度，Specified 为一个指定用户配置独立额度。相同子资源类型、配额类型和周期下，启用的指定用户规则优先。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>UserScope=Specified 时必填一个用户 ID。UserScope=Each 时省略或传空串。去除首尾 ASCII 空白后长度为 1～128 字节，区分大小写，仅支持英文字母、数字和字符 _、-、.、@。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type CheckCloudNativeAPIGatewayAIQuotaConflictRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li><li>ConsumerGroup： 消费者组 / 组织节点</li><li>ModelService： 模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： 总token</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li><li>Year： 年</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>资源 ID。Consumer 传消费者 ID；ResourceType=ConsumerGroup 时填写组织节点 UUID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>配额子资源类型</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li><li>MCPServer： MCP服务</li><li>MCPTool： MCP工具</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>仅 ResourceType=User 时必填。Each 为每个用户配置独立额度，Specified 为一个指定用户配置独立额度。相同子资源类型、配额类型和周期下，启用的指定用户规则优先。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>UserScope=Specified 时必填一个用户 ID。UserScope=Each 时省略或传空串。去除首尾 ASCII 空白后长度为 1～128 字节，区分大小写，仅支持英文字母、数字和字符 _、-、.、@。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

func (r *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayAIQuotaConflictRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "ResourceId")
	delete(f, "SubResourceType")
	delete(f, "UserScope")
	delete(f, "UserId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayAIQuotaConflictRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayAIQuotaConflictResponseParams struct {
	// <p>是否冲突</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayAIQuotaConflictResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayAIQuotaConflictResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayAIQuotaConflictResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayAIQuotaConflictResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPRouteMatchRequestParams struct {
	// <p>网关 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Modify时用于排除自身的Route ID</p>
	ExcludeRouteId *string `json:"ExcludeRouteId,omitnil,omitempty" name:"ExcludeRouteId"`

	// <p>Head匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>path的匹配方式</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`
}

type CheckCloudNativeAPIGatewayMCPRouteMatchRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>Modify时用于排除自身的Route ID</p>
	ExcludeRouteId *string `json:"ExcludeRouteId,omitnil,omitempty" name:"ExcludeRouteId"`

	// <p>Head匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>path的匹配方式</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`
}

func (r *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPRouteMatchRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ExcludeRouteId")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Path")
	delete(f, "PathMatchType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayMCPRouteMatchRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPRouteMatchResponseParams struct {
	// <p>是否冲突</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *AIGWMCPRouteCheckResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayMCPRouteMatchResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayMCPRouteMatchResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayMCPRouteMatchResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPRouteMatchResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPToolVersionExistRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本id</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type CheckCloudNativeAPIGatewayMCPToolVersionExistRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本id</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CheckCloudNativeAPIGatewayMCPToolVersionExistRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CheckCloudNativeAPIGatewayMCPToolVersionExistResponseParams struct {
	// <p>版本是否存在</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CheckCloudNativeAPIGatewayMCPToolVersionExistResponse struct {
	*tchttp.BaseResponse
	Response *CheckCloudNativeAPIGatewayMCPToolVersionExistResponseParams `json:"Response"`
}

func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CheckCloudNativeAPIGatewayMCPToolVersionExistResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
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

	// <p>消费者模型范围</p>
	ConsumerDirectModelScopes []*AIGWAuthModelScopeItem `json:"ConsumerDirectModelScopes,omitnil,omitempty" name:"ConsumerDirectModelScopes"`

	// <p>消费者密钥模型范围</p>
	SecretKeyModelScopes []*AIGWAuthModelScopeItem `json:"SecretKeyModelScopes,omitnil,omitempty" name:"SecretKeyModelScopes"`

	// <p>请求优先级配置</p>
	PriorityScheduleConfig *AIGWPriorityScheduleConfig `json:"PriorityScheduleConfig,omitnil,omitempty" name:"PriorityScheduleConfig"`

	// <p>模型API是否支持Playground调试</p>
	PlaygroundAvailable *bool `json:"PlaygroundAvailable,omitnil,omitempty" name:"PlaygroundAvailable"`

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

type CloudNativeAPIGatewayNodeConfig struct {
	// <p>节点配置, 1c2g|2c4g|4c8g|8c16g。</p>
	Specification *string `json:"Specification,omitnil,omitempty" name:"Specification"`

	// <p>节点数量，2-9。</p>
	Number *int64 `json:"Number,omitnil,omitempty" name:"Number"`
}

type CloudNativeAPIGatewayVpcConfig struct {
	// 私有网络ID。
	VpcId *string `json:"VpcId,omitnil,omitempty" name:"VpcId"`

	// 子网ID。
	SubnetId *string `json:"SubnetId,omitnil,omitempty" name:"SubnetId"`
}

// Predefined struct for user
type CompareCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>对比源版本号</p>
	BaseVersion *string `json:"BaseVersion,omitnil,omitempty" name:"BaseVersion"`

	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>对比目标版本号</p>
	TargetVersion *string `json:"TargetVersion,omitnil,omitempty" name:"TargetVersion"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type CompareCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>对比源版本号</p>
	BaseVersion *string `json:"BaseVersion,omitnil,omitempty" name:"BaseVersion"`

	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>对比目标版本号</p>
	TargetVersion *string `json:"TargetVersion,omitnil,omitempty" name:"TargetVersion"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *CompareCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CompareCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "BaseVersion")
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "TargetVersion")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CompareCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CompareCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>对比总结</p>
	Result *AIGWChangeSummary `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CompareCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *CompareCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *CompareCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CompareCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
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
type CreateAIGWLLMAutoRouteRecommendationRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>候选模型服务 ID 列表，2 到 200 项，不能重复。每个服务属于本实例，指定模型，且至少有一个能力特性</p>
	ModelServiceIds []*string `json:"ModelServiceIds,omitnil,omitempty" name:"ModelServiceIds"`
}

type CreateAIGWLLMAutoRouteRecommendationRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>候选模型服务 ID 列表，2 到 200 项，不能重复。每个服务属于本实例，指定模型，且至少有一个能力特性</p>
	ModelServiceIds []*string `json:"ModelServiceIds,omitnil,omitempty" name:"ModelServiceIds"`
}

func (r *CreateAIGWLLMAutoRouteRecommendationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWLLMAutoRouteRecommendationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelServiceIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWLLMAutoRouteRecommendationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWLLMAutoRouteRecommendationResponseParams struct {
	// <p>创建结果。ID 为推荐任务 ID</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWLLMAutoRouteRecommendationResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWLLMAutoRouteRecommendationResponseParams `json:"Response"`
}

func (r *CreateAIGWLLMAutoRouteRecommendationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWLLMAutoRouteRecommendationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWMAGRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型名称列表</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type CreateAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG 名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型名称列表</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

func (r *CreateAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ModelNames")
	delete(f, "Description")
	delete(f, "AllowedModels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateAIGWMAGResponseParams struct {
	// <p>创建结果。包含成功标识与新建资源 ID。</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *CreateAIGWMAGResponseParams `json:"Response"`
}

func (r *CreateAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li><li>ConsumerGroup： 消费者组 / 组织节点</li><li>ModelService： 模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： token总数</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li><li>Year： 年</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>消费者 ID。ResourceType=ConsumerGroup 时填写组织节点 UUID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>启动</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul><p>Scope=Specified场景，强制为Reject</p>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Consumer粒度下某配额资源的子资源范围</p><p>枚举值：</p><ul><li>All： 某配额资源的全部子资源</li><li>Specified： 某配额资源的指定子资源</li></ul><p>Scope 切换时必传（All / Specified）；不传表示不切换</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Consumer粒度下的配额资源类型</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Consumer粒度下的配额资源的子资源信息列表</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>超量百分比，仅 Consumer 开启 SetExceedPercentage 时设置，范围 1～100；ConsumerGroup 不支持超量百分比。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月末结转额度上限，QuotaCarryOverEnabled=true 时必填，需 &gt;0 且 ≤ QuotaLimit；QuotaCarryOverEnabled=false 时忽略该字段</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>仅 ResourceType=User 时必填。Each 为每个用户配置独立额度，Specified 为一个指定用户配置独立额度。相同子资源类型、配额类型和周期下，启用的指定用户规则优先。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>UserScope=Specified 时必填一个用户 ID。UserScope=Each 时省略或传空串。去除首尾 ASCII 空白后长度为 1～128 字节，区分大小写，仅支持英文字母、数字和字符 _、-、.、@。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

type CreateCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>Consumer： 消费者</li><li>ConsumerGroup： 消费者组 / 组织节点</li><li>ModelService： 模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： token总数</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li><li>Year： 年</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>消费者 ID。ResourceType=ConsumerGroup 时填写组织节点 UUID。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>启动</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul><p>Scope=Specified场景，强制为Reject</p>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>Consumer粒度下某配额资源的子资源范围</p><p>枚举值：</p><ul><li>All： 某配额资源的全部子资源</li><li>Specified： 某配额资源的指定子资源</li></ul><p>Scope 切换时必传（All / Specified）；不传表示不切换</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>Consumer粒度下的配额资源类型</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul><p>默认值：ModelService</p>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>Consumer粒度下的配额资源的子资源信息列表</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>超量百分比，仅 Consumer 开启 SetExceedPercentage 时设置，范围 1～100；ConsumerGroup 不支持超量百分比。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月末结转额度上限，QuotaCarryOverEnabled=true 时必填，需 &gt;0 且 ≤ QuotaLimit；QuotaCarryOverEnabled=false 时忽略该字段</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`

	// <p>仅 ResourceType=User 时必填。Each 为每个用户配置独立额度，Specified 为一个指定用户配置独立额度。相同子资源类型、配额类型和周期下，启用的指定用户规则优先。</p>
	UserScope *string `json:"UserScope,omitnil,omitempty" name:"UserScope"`

	// <p>UserScope=Specified 时必填一个用户 ID。UserScope=Each 时省略或传空串。去除首尾 ASCII 空白后长度为 1～128 字节，区分大小写，仅支持英文字母、数字和字符 _、-、.、@。</p>
	UserId *string `json:"UserId,omitnil,omitempty" name:"UserId"`
}

func (r *CreateCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "ResourceId")
	delete(f, "Enabled")
	delete(f, "QuotaLimit")
	delete(f, "ExceedAction")
	delete(f, "CacheHitStat")
	delete(f, "Scope")
	delete(f, "SubResourceType")
	delete(f, "SubResources")
	delete(f, "SetExceedPercentage")
	delete(f, "ExceedPercentage")
	delete(f, "QuotaCarryOverEnabled")
	delete(f, "QuotaCarryOverLimit")
	delete(f, "UserScope")
	delete(f, "UserId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>创建结果</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>来源类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Database： 数据库</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>服务来源名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>来源产品：- TSFNacos：TSF Nacos</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>来源详情</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>来源类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Database： 数据库</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>服务来源名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>来源产品：- TSFNacos：TSF Nacos</p>
	SourceProduct *string `json:"SourceProduct,omitnil,omitempty" name:"SourceProduct"`

	// <p>来源详情</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceType")
	delete(f, "SourceName")
	delete(f, "SourceProduct")
	delete(f, "SourceInfo")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// <p>创建结果</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayCertificateRequestParams struct {
	// <p>ssl平台证书 Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR：  服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 作为服务端证书</li><li>CLIENT： 作为客户端证书</li></ul><p>默认值：SERVER</p>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书私钥（已废弃，请使用 CertId 通过SSL平台管理证书）</p>
	//
	// Deprecated: Key is deprecated.
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书PEM格式内容（已废弃，请使用 CertId 通过SSL平台管理证书）</p>
	//
	// Deprecated: Crt is deprecated.
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`
}

type CreateCloudNativeAPIGatewayCertificateRequest struct {
	*tchttp.BaseRequest
	
	// <p>ssl平台证书 Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR：  服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 作为服务端证书</li><li>CLIENT： 作为客户端证书</li></ul><p>默认值：SERVER</p>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书私钥（已废弃，请使用 CertId 通过SSL平台管理证书）</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书PEM格式内容（已废弃，请使用 CertId 通过SSL平台管理证书）</p>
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
	delete(f, "CertId")
	delete(f, "GatewayId")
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
	// <p>网关实例id</p>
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
	
	// <p>网关实例id</p>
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
type CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequestParams struct {
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>关联的模型服务 ID，目前限制了一个模型 API 只能关联一个模型服务。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>标准模型名称</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关 id。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID，全局唯一标识</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>关联的模型服务 ID，目前限制了一个模型 API 只能关联一个模型服务。</p>
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`

	// <p>标准模型名称</p>
	StandardModelName *string `json:"StandardModelName,omitnil,omitempty" name:"StandardModelName"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "ModelServiceId")
	delete(f, "StandardModelName")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponseParams struct {
	// <p>是否成功</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse) FromJsonString(s string) error {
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
type CreateCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型提供商的Type类型</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>单价类型支持 Fixed、Tiered、TimeBased，多模态计价仅支持 Fixed。</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>计价单位支持 Per1KTokens、Per1MTokens、PerSecond、PerMinute、Per1KCharacters、Per10KCharacters、PerImage、PerRequest、PerCredit（按积分），新格式的所有计费项共用目录 PriceUnits 中的一个单位。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>模型单价货币类型</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul><p>当前仅支持CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>自定义供应商 ID。只有 provider- 前缀才绑定；不传或空串表示不绑定。其他取值忽略，不落库、不下发。</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>缓存命中模型输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型阶梯价</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>分时段计价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计价未命中任意时间段时的默认单价</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>额外参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>模型场景支持 Chat、Embedding、Rerank、Video、ASR、TTS、Image，多模态创建时使用目录返回的场景。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>目录接口返回的稳定ID；新ID为32位无连字符UUID，兼容历史ID，上限64字符。多模态创建必填。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>启用中的目录版本，多模态创建时必填。</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>多模态创建时填写 1 至 256 个目录计费项及单价，序列化后最多 65535 字节。</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

type CreateCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型提供商的Type类型</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>单价类型支持 Fixed、Tiered、TimeBased，多模态计价仅支持 Fixed。</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>计价单位支持 Per1KTokens、Per1MTokens、PerSecond、PerMinute、Per1KCharacters、Per10KCharacters、PerImage、PerRequest、PerCredit（按积分），新格式的所有计费项共用目录 PriceUnits 中的一个单位。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>模型单价货币类型</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul><p>当前仅支持CNY</p>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>自定义供应商 ID。只有 provider- 前缀才绑定；不传或空串表示不绑定。其他取值忽略，不落库、不下发。</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>缓存命中模型输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型阶梯价</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>分时段计价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计价未命中任意时间段时的默认单价</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>额外参数</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>模型场景支持 Chat、Embedding、Rerank、Video、ASR、TTS、Image，多模态创建时使用目录返回的场景。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>目录接口返回的稳定ID；新ID为32位无连字符UUID，兼容历史ID，上限64字符。多模态创建必填。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>启用中的目录版本，多模态创建时必填。</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>多模态创建时填写 1 至 256 个目录计费项及单价，序列化后最多 65535 字节。</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Provider")
	delete(f, "ModelName")
	delete(f, "PriceType")
	delete(f, "PriceUnit")
	delete(f, "Currency")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "InputPrice")
	delete(f, "OutputPrice")
	delete(f, "CachedInputPrice")
	delete(f, "Tiers")
	delete(f, "TimePeriods")
	delete(f, "DefaultPrice")
	delete(f, "ExtParams")
	delete(f, "SceneType")
	delete(f, "CatalogId")
	delete(f, "CatalogVersion")
	delete(f, "PriceItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// <p>创建模型单价配置结果</p>
	Result *AIGWLLMModelPriceCreationResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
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
type CreateCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>路径匹配规则</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>route优先级</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type CreateCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>路径匹配规则</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>route优先级</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *CreateCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Description")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Name")
	delete(f, "Path")
	delete(f, "PathMatchType")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *AIGWCreateMCPRouteResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP服务类型</p><p>枚举值：</p><ul><li>MCP： MCP</li><li>Rest2MCP： Rest2MCP</li><li>Database： Database</li></ul>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>传输协议：StreamableHttp或SSE</p><p>枚举值：</p><ul><li>StreamableHttp： Streamable HTTP</li><li>SSE： Server-Sent Events</li></ul>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>后端类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Registry： 普通注册中心</li><li>HostIP： 域名或ip</li><li>VirtualMCPServer： 虚拟MCPServer</li><li>DNS： 私有域名</li><li>Kubernetes： Kubernetes服务</li><li>Database： 数据库</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>注册中心来源信息</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>会话配置</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>超时时间，单位ms，最大60000</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>重试次数，最大3次</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>日志采集配置</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>服务级参数改写规则</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Rest2MCP类型服务的响应格式</p><p>枚举值：</p><ul><li>text/event-stream： 流式传输</li><li>application/json： json格式</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>数据库映射配置</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type CreateCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP服务类型</p><p>枚举值：</p><ul><li>MCP： MCP</li><li>Rest2MCP： Rest2MCP</li><li>Database： Database</li></ul>
	ServerType *string `json:"ServerType,omitnil,omitempty" name:"ServerType"`

	// <p>传输协议：StreamableHttp或SSE</p><p>枚举值：</p><ul><li>StreamableHttp： Streamable HTTP</li><li>SSE： Server-Sent Events</li></ul>
	Transport *string `json:"Transport,omitnil,omitempty" name:"Transport"`

	// <p>后端类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Registry： 普通注册中心</li><li>HostIP： 域名或ip</li><li>VirtualMCPServer： 虚拟MCPServer</li><li>DNS： 私有域名</li><li>Kubernetes： Kubernetes服务</li><li>Database： 数据库</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>注册中心来源信息</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>会话配置</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>超时时间，单位ms，最大60000</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>重试次数，最大3次</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>日志采集配置</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>服务级参数改写规则</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Rest2MCP类型服务的响应格式</p><p>枚举值：</p><ul><li>text/event-stream： 流式传输</li><li>application/json： json格式</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>数据库映射配置</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

func (r *CreateCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "DisplayName")
	delete(f, "ServerType")
	delete(f, "Transport")
	delete(f, "UpstreamType")
	delete(f, "UpstreamInfo")
	delete(f, "SessionConfig")
	delete(f, "Timeout")
	delete(f, "RetryCount")
	delete(f, "Description")
	delete(f, "EnableHealthCheck")
	delete(f, "HealthCheck")
	delete(f, "PreserveHost")
	delete(f, "LogConfig")
	delete(f, "ParamRewriteConfig")
	delete(f, "ResponseContentType")
	delete(f, "MappingConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPServerResponseParams struct {
	// <p>创建结果</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolGroupRequestParams struct {
	// <p>MCP分组的展示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP 分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tool名称冲突处理策略</p><p>枚举值：</p><ul><li>AutoPrefix： 分组内已有的同名tool时自动增加MCP 名称作为前缀</li><li>Reject： 不允许存在同名的Tool</li></ul>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP分组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP 分组内的允许的最大工具数量</p><p>取值范围：[1, 100]</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`
}

type CreateCloudNativeAPIGatewayMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>MCP分组的展示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP 分组名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>Tool名称冲突处理策略</p><p>枚举值：</p><ul><li>AutoPrefix： 分组内已有的同名tool时自动增加MCP 名称作为前缀</li><li>Reject： 不允许存在同名的Tool</li></ul>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP分组描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP 分组内的允许的最大工具数量</p><p>取值范围：[1, 100]</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "DisplayName")
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "ConflictStrategy")
	delete(f, "Description")
	delete(f, "ToolCountLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolGroupResponseParams struct {
	// <p>MCP Tool分组的创建结果</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPToolGroupResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server Id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>内容类型</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>方法</p><p>枚举值：</p><ul><li>GET： GET</li><li>POST： POST</li><li>PUT： PUT</li><li>DELETE： DELETE</li><li>PATCH： PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>服务 id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>输入</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type CreateCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server Id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>内容类型</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>方法</p><p>枚举值：</p><ul><li>GET： GET</li><li>POST： POST</li><li>PUT： PUT</li><li>DELETE： DELETE</li><li>PATCH： PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>服务 id</p>
	ServiceId *string `json:"ServiceId,omitnil,omitempty" name:"ServiceId"`

	// <p>输入</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ContentType")
	delete(f, "Name")
	delete(f, "Method")
	delete(f, "Path")
	delete(f, "DisplayName")
	delete(f, "ServiceId")
	delete(f, "InputParams")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "CreateCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type CreateCloudNativeAPIGatewayMCPToolResponseParams struct {
	// <p>创建结果</p>
	Result *CNAPIGwCreateCommonResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type CreateCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *CreateCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *CreateCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *CreateCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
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

	// <p>是否开启HTTP 80 端口访问</p>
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

	// <p>是否开启HTTP 80 端口访问</p>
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

// Predefined struct for user
type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequestParams struct {
	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制类型：whiteList｜blackList
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type CreateOrModifyCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// cidr｜ip
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// 是否启用插件
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 访问控制类型：whiteList｜blackList
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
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
	delete(f, "AddressList")
	delete(f, "Enabled")
	delete(f, "GatewayId")
	delete(f, "RestrictionType")
	delete(f, "SourceId")
	delete(f, "SourceType")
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
type DeleteAIGWLLMCustomModelRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>自定义模型 ID。以 cm- 开头，其余仅允许字母、数字、-、_、.，且属于本实例。创建接口返回的 ID 为 cm- 加 8 位十六进制。</p>
	CustomModelId *string `json:"CustomModelId,omitnil,omitempty" name:"CustomModelId"`
}

type DeleteAIGWLLMCustomModelRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>自定义模型 ID。以 cm- 开头，其余仅允许字母、数字、-、_、.，且属于本实例。创建接口返回的 ID 为 cm- 加 8 位十六进制。</p>
	CustomModelId *string `json:"CustomModelId,omitnil,omitempty" name:"CustomModelId"`
}

func (r *DeleteAIGWLLMCustomModelRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWLLMCustomModelRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "CustomModelId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWLLMCustomModelRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWLLMCustomModelResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWLLMCustomModelResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWLLMCustomModelResponseParams `json:"Response"`
}

func (r *DeleteAIGWLLMCustomModelResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWLLMCustomModelResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWMAGRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

type DeleteAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

func (r *DeleteAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteAIGWMAGResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *DeleteAIGWMAGResponseParams `json:"Response"`
}

func (r *DeleteAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DeleteCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DeleteCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务来源id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>服务来源类型</p><p>枚举值：</p><ul><li>Registry： 普通注册中心</li><li>MCPRegistry： MCP注册中心</li><li>DNS： 域名服务</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DeleteCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务来源id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>服务来源类型</p><p>枚举值：</p><ul><li>Registry： 普通注册中心</li><li>MCPRegistry： MCP注册中心</li><li>DNS： 域名服务</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

func (r *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceId")
	delete(f, "SourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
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

	// 消费者组ID<p>CustomOrganization 时必须为当前网关自定义部门 UUID，保留系统节点、子部门、成员与授权/MCP 依赖检查。Legacy 原 cg-* 及已有 UUID 兼容行为不变。成功响应不新增 Result。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者组ID<p>CustomOrganization 时必须为当前网关自定义部门 UUID，保留系统节点、子部门、成员与授权/MCP 依赖检查。Legacy 原 cg-* 及已有 UUID 兼容行为不变。成功响应不新增 Result。</p>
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

	// 消费者ID<p>CustomOrganization 仅允许手工/存量消费者，拒绝目录来源、非空 SyncSourceId、Public 和只读保留对象，即使原源已删除也不借此入口清理。删除复用原依赖检查及全归属/凭证/授权清理，Legacy 原行为不变。成功响应不新增 Result。</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>调用业务来源，可选 Legacy 或 CustomOrganization；省略或空串按 Legacy。Legacy 保持原行为，CustomOrganization 用于自定义组织架构。该字段不替代鉴权，不改变资源归属，不覆盖 RequestSource。来源保存在操作记录请求内容中。</p>
	OperationSource *string `json:"OperationSource,omitnil,omitempty" name:"OperationSource"`
}

type DeleteCloudNativeAPIGatewayConsumerRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 消费者ID<p>CustomOrganization 仅允许手工/存量消费者，拒绝目录来源、非空 SyncSourceId、Public 和只读保留对象，即使原源已删除也不借此入口清理。删除复用原依赖检查及全归属/凭证/授权清理，Legacy 原行为不变。成功响应不新增 Result。</p>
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

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DeleteCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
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
	delete(f, "SourceId")
	delete(f, "SourceType")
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
type DeleteCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DeleteCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequestParams struct {
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型 API ID，全局唯一标识
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// 关联的模型服务 ID，目前限制了一个模型 API 只能关联一个模型服务。
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest struct {
	*tchttp.BaseRequest
	
	// 网关 id。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 模型 API ID，全局唯一标识
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// 关联的模型服务 ID，目前限制了一个模型 API 只能关联一个模型服务。
	ModelServiceId *string `json:"ModelServiceId,omitnil,omitempty" name:"ModelServiceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "ModelServiceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponseParams struct {
	// 是否成功
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelAPIBindModelServiceResponse) FromJsonString(s string) error {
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
type DeleteCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型价格ID</p>
	//
	// Deprecated: Id is deprecated.
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型单价配置UUID</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

type DeleteCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型价格ID</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型单价配置UUID</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "ModelPriceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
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
type DeleteCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>云原生API网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>云原生API网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPServerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolGroupRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DeleteCloudNativeAPIGatewayMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolGroupResponseParams struct {
	// <p>删除结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPToolGroupResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>工具id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP 服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DeleteCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>工具id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>MCP 服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ToolId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type DeleteCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DeleteCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DeleteCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>删除mcp tool版本结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DeleteCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *DeleteCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *DeleteCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DeleteCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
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
type DescribeAIGWConsumerGroupAIQuotaAllocationRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>当前消费者组的组织 UUID，与 ResourceType=ConsumerGroup 配额的 ResourceId 相同。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>配额类型：RequestCount、TotalToken、Cost。</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期：Day（日）、Week（周）、Month（月）、Year（年）、Unlimit（不按周期重置，不表示额度无限）。</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

type DescribeAIGWConsumerGroupAIQuotaAllocationRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>当前消费者组的组织 UUID，与 ResourceType=ConsumerGroup 配额的 ResourceId 相同。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>配额类型：RequestCount、TotalToken、Cost。</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期：Day（日）、Week（周）、Month（月）、Year（年）、Unlimit（不按周期重置，不表示额度无限）。</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaAllocationRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWConsumerGroupAIQuotaAllocationRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaAllocationResponseParams struct {
	// <p>查询消费者组配额分配建议结果</p>
	Result *AIGWConsumerGroupAIQuotaAllocationResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWConsumerGroupAIQuotaAllocationResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWConsumerGroupAIQuotaAllocationResponseParams `json:"Response"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaAllocationResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaAllocationResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaListRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>当前消费者组的组织 UUID，与 ResourceType=ConsumerGroup 配额的 ResourceId 相同。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>关系范围。CurrentAndAncestors：当前组及沿全部父边可达的祖先；DescendantsAndDirectConsumers：沿全部子边可达的所有后代组，以及本组存在且未软删除的全部直属消费者，不含后代组成员。自定义和同步组织均不按 IsPrimary 筛选，重复资源按类型和 UUID 去重。</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>每页规则数，必填，范围 1～100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>可选，RequestCount、TotalToken、Cost；省略查询全部类型。</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期：Day（日）、Week（周）、Month（月）、Year（年）、Unlimit（不按周期重置，不表示额度无限）。 可选，省略查询全部周期。</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>告警等级过滤，可选 Normal、Warning、NearLimit、Exceeded，最多 4 项。仅过滤列表，不影响全范围 AlarmStatistics。</p>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`

	// <p>分页偏移量，可选，默认 0，不能小于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWConsumerGroupAIQuotaListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>当前消费者组的组织 UUID，与 ResourceType=ConsumerGroup 配额的 ResourceId 相同。</p>
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// <p>关系范围。CurrentAndAncestors：当前组及沿全部父边可达的祖先；DescendantsAndDirectConsumers：沿全部子边可达的所有后代组，以及本组存在且未软删除的全部直属消费者，不含后代组成员。自定义和同步组织均不按 IsPrimary 筛选，重复资源按类型和 UUID 去重。</p>
	RelationType *string `json:"RelationType,omitnil,omitempty" name:"RelationType"`

	// <p>每页规则数，必填，范围 1～100。</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>可选，RequestCount、TotalToken、Cost；省略查询全部类型。</p>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期：Day（日）、Week（周）、Month（月）、Year（年）、Unlimit（不按周期重置，不表示额度无限）。 可选，省略查询全部周期。</p>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>告警等级过滤，可选 Normal、Warning、NearLimit、Exceeded，最多 4 项。仅过滤列表，不影响全范围 AlarmStatistics。</p>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`

	// <p>分页偏移量，可选，默认 0，不能小于 0。</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ConsumerGroupId")
	delete(f, "RelationType")
	delete(f, "Limit")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "AlarmLevels")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWConsumerGroupAIQuotaListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWConsumerGroupAIQuotaListResponseParams struct {
	// <p>查询消费者组关联配额列表结果</p>
	Result *AIGWConsumerGroupAIQuotaListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWConsumerGroupAIQuotaListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWConsumerGroupAIQuotaListResponseParams `json:"Response"`
}

func (r *DescribeAIGWConsumerGroupAIQuotaListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWConsumerGroupAIQuotaListResponse) FromJsonString(s string) error {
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
type DescribeAIGWLLMModelAPIIPRestrictionRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型API ID</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

type DescribeAIGWLLMModelAPIIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型API ID</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`
}

func (r *DescribeAIGWLLMModelAPIIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelAPIIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWLLMModelAPIIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelAPIIPRestrictionResponseParams struct {
	// <p>IP 黑白名单配置</p>
	Result *AIGWLLMIPRestrictionResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWLLMModelAPIIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWLLMModelAPIIPRestrictionResponseParams `json:"Response"`
}

func (r *DescribeAIGWLLMModelAPIIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelAPIIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelBillingCatalogsRequestParams struct {
	// <p>网关实例ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>供应商type，最多64字符。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>最多6项：Embedding / Rerank / Video / ASR / TTS / Image。</p>
	SceneTypes []*string `json:"SceneTypes,omitnil,omitempty" name:"SceneTypes"`

	// <p>按目录ID精确筛选，上限64字符，新ID为32位无连字符UUID。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>匹配模型ID及目录模型展示名，最多128字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>每页条数，默认20，最大200。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，默认0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeAIGWLLMModelBillingCatalogsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>供应商type，最多64字符。</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>最多6项：Embedding / Rerank / Video / ASR / TTS / Image。</p>
	SceneTypes []*string `json:"SceneTypes,omitnil,omitempty" name:"SceneTypes"`

	// <p>按目录ID精确筛选，上限64字符，新ID为32位无连字符UUID。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>匹配模型ID及目录模型展示名，最多128字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>每页条数，默认20，最大200。</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移量，默认0。</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeAIGWLLMModelBillingCatalogsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelBillingCatalogsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Provider")
	delete(f, "SceneTypes")
	delete(f, "CatalogId")
	delete(f, "Keyword")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWLLMModelBillingCatalogsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWLLMModelBillingCatalogsResponseParams struct {
	// <p>模型计费目录查询结果。</p>
	Result *AIGWLLMModelBillingCatalogsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWLLMModelBillingCatalogsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWLLMModelBillingCatalogsResponseParams `json:"Response"`
}

func (r *DescribeAIGWLLMModelBillingCatalogsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWLLMModelBillingCatalogsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGListRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件：支持 Name（MAG 名称）/ ModelName（模型名称，如 gpt-4o）/ Provider（供应商）</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeAIGWMAGListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页条数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤条件：支持 Name（MAG 名称）/ ModelName（模型名称，如 gpt-4o）/ Provider（供应商）</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeAIGWMAGListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWMAGListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGListResponseParams struct {
	// <p>分组列表</p>
	Result *AIGWMAGList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWMAGListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWMAGListResponseParams `json:"Response"`
}

func (r *DescribeAIGWMAGListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

type DescribeAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`
}

func (r *DescribeAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeAIGWMAGResponseParams struct {
	// <p>MAG详情</p>
	Result *AIGWMAGDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *DescribeAIGWMAGResponseParams `json:"Response"`
}

func (r *DescribeAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeAIGWMAGResponse) FromJsonString(s string) error {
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
	// <p>服务及路由查询结果</p>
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
type DescribeCloudNativeAPIGatewayAIQuotaListRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>开始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>ResourceType=User 时按用户 ID 区分大小写地进行字面子串匹配，最多 128 字节，仅命中指定用户规则；空串不筛选。其他主体沿用原关键字搜索，最长 60 个字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 可选过滤条件，不同 Name 为 AND，同一 Values 为 OR。支持 ResourceType（单值 Consumer、ConsumerGroup、ModelService 或 User，省略默认 Consumer）、ResourceId（资源 ID，1～100 项）、ConsumerId（仅 Consumer 可用）、Source（Manual / Default / DefaultPolicy）、QuotaId、QuotaType（RequestCount / TotalToken / Cost）、PeriodUnit（Day / Week / Month / Year / Unlimit）。Values 不得为空，QuotaId、QuotaType、PeriodUnit 各为 1～100 项。ConsumerGroup 使用 ResourceId，不使用 ConsumerId；不自动展开上下级。Source 省略时排除 DefaultPolicy。<p>User 页签显式传 ResourceType=[User]。User 支持 UserId、UserScope（Each 或 Specified）、QuotaId、QuotaType、PeriodUnit、ResourceId 和 Source。每个筛选项除 ResourceType 单值外可带 1～100 个值。各条件间为 AND，同一 Values 内为 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>配额预警级别</p><p>枚举值：</p><ul><li>Normal： 正常</li><li>Warning： 预警</li><li>NearLimit： 临近超限</li><li>Exceeded： 超限</li></ul>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`
}

type DescribeCloudNativeAPIGatewayAIQuotaListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>每页数量</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>开始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>ResourceType=User 时按用户 ID 区分大小写地进行字面子串匹配，最多 128 字节，仅命中指定用户规则；空串不筛选。其他主体沿用原关键字搜索，最长 60 个字符。</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// 可选过滤条件，不同 Name 为 AND，同一 Values 为 OR。支持 ResourceType（单值 Consumer、ConsumerGroup、ModelService 或 User，省略默认 Consumer）、ResourceId（资源 ID，1～100 项）、ConsumerId（仅 Consumer 可用）、Source（Manual / Default / DefaultPolicy）、QuotaId、QuotaType（RequestCount / TotalToken / Cost）、PeriodUnit（Day / Week / Month / Year / Unlimit）。Values 不得为空，QuotaId、QuotaType、PeriodUnit 各为 1～100 项。ConsumerGroup 使用 ResourceId，不使用 ConsumerId；不自动展开上下级。Source 省略时排除 DefaultPolicy。<p>User 页签显式传 ResourceType=[User]。User 支持 UserId、UserScope（Each 或 Specified）、QuotaId、QuotaType、PeriodUnit、ResourceId 和 Source。每个筛选项除 ResourceType 单值外可带 1～100 个值。各条件间为 AND，同一 Values 内为 OR。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>配额预警级别</p><p>枚举值：</p><ul><li>Normal： 正常</li><li>Warning： 预警</li><li>NearLimit： 临近超限</li><li>Exceeded： 超限</li></ul>
	AlarmLevels []*string `json:"AlarmLevels,omitnil,omitempty" name:"AlarmLevels"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	delete(f, "Filters")
	delete(f, "AlarmLevels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIQuotaListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaListResponseParams struct {
	// <p>配额列表</p>
	Result *AIGWQuotaList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIQuotaListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIQuotaListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额 id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

type DescribeCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额 id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>配额详情</p>
	Result *AIGWQuotaDetail `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIServiceSourceListRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>搜索关键词</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayAIServiceSourceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>搜索关键词</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>过滤条件</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayAIServiceSourceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayAIServiceSourceListResponseParams struct {
	// <p>MCP Server 列表结果</p>
	Result *CNAPIGwAIServiceSourceList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayAIServiceSourceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayAIServiceSourceListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayAIServiceSourceListResponse) FromJsonString(s string) error {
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
	// 证书详情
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

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>仅查询指定同步源产生的消费者。</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>仅查询不属于外部同步源的消费者；不能与 SyncSourceId 同时设置。</p>
	WithoutSyncSource *bool `json:"WithoutSyncSource,omitnil,omitempty" name:"WithoutSyncSource"`

	// <p>消费者来源筛选：manual / sync（小写），与现有控制面校验一致。</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>目录消费者状态筛选：active / disabled / soft_deleted（小写）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type DescribeCloudNativeAPIGatewayConsumerListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>页显示条数，最大20</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>起始位置</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>仅查询指定同步源产生的消费者。</p>
	SyncSourceId *string `json:"SyncSourceId,omitnil,omitempty" name:"SyncSourceId"`

	// <p>仅查询不属于外部同步源的消费者；不能与 SyncSourceId 同时设置。</p>
	WithoutSyncSource *bool `json:"WithoutSyncSource,omitnil,omitempty" name:"WithoutSyncSource"`

	// <p>消费者来源筛选：manual / sync（小写），与现有控制面校验一致。</p>
	Origin *string `json:"Origin,omitnil,omitempty" name:"Origin"`

	// <p>目录消费者状态筛选：active / disabled / soft_deleted（小写）。</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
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
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	delete(f, "SyncSourceId")
	delete(f, "WithoutSyncSource")
	delete(f, "Origin")
	delete(f, "Status")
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

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
}

type DescribeCloudNativeAPIGatewayIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// 网关ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 路由或服务的id
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route|service
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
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
	delete(f, "SourceId")
	delete(f, "SourceType")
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
type DescribeCloudNativeAPIGatewayLLMCacheListRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

type DescribeCloudNativeAPIGatewayLLMCacheListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页偏移量</p>
	Offset *int64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>分页大小</p>
	Limit *int64 `json:"Limit,omitnil,omitempty" name:"Limit"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Offset")
	delete(f, "Limit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheListResponseParams struct {
	// <p>请求结果</p>
	Result *AIGWLLMCacheConfigList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheOverviewRequestParams struct {
	// <p>网关实例</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheOverviewRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheOverviewResponseParams struct {
	// <p>AI缓存配置汇总信息</p>
	Result *AIGWLLMCacheConfigStatistics `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheOverviewResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMCacheRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMCacheResponseParams struct {
	// <p>AI缓存配置</p>
	Result *AIGWLLMCacheConfig `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMCacheResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMCacheResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMCacheResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMCacheResponse) FromJsonString(s string) error {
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
type DescribeCloudNativeAPIGatewayLLMModelPriceListRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 过滤条件，Name支持Provider、PriceType、PriceUnit、CustomProviderName、CustomProviderId、SceneType；SceneType仅作分类，不改变价格唯一身份。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模型服务/模型供应商 关键字模糊查询</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页查询限制</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 是否仅返回可应用官方价的单价。可选且不设置默认值；显式传入优先于旧拼写OnlyAppliableOfficialPrice，包括false。
	OnlyApplicableOfficialPrice *bool `json:"OnlyApplicableOfficialPrice,omitnil,omitempty" name:"OnlyApplicableOfficialPrice"`
}

type DescribeCloudNativeAPIGatewayLLMModelPriceListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 过滤条件，Name支持Provider、PriceType、PriceUnit、CustomProviderName、CustomProviderId、SceneType；SceneType仅作分类，不改变价格唯一身份。
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>模型服务/模型供应商 关键字模糊查询</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页查询限制</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// 是否仅返回可应用官方价的单价。可选且不设置默认值；显式传入优先于旧拼写OnlyAppliableOfficialPrice，包括false。
	OnlyApplicableOfficialPrice *bool `json:"OnlyApplicableOfficialPrice,omitnil,omitempty" name:"OnlyApplicableOfficialPrice"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Filters")
	delete(f, "Keyword")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "OnlyApplicableOfficialPrice")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMModelPriceListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMModelPriceListResponseParams struct {
	// <p>模型单价配置列表查询结果</p>
	Result *AIGWLLMModelPriceListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMModelPriceListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMModelPriceListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMModelPriceListResponse) FromJsonString(s string) error {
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
type DescribeCloudNativeAPIGatewayLLMParamRewritesV2RequestParams struct {
	// <p>网关实例 ID。可通过 DescribeCloudNativeAPIGateways 接口获取。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型。取值：</p><ul><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源 ID。模型 API 可通过 DescribeCloudNativeAPIGatewayLLMModelAPIs 接口获取，模型服务可通过 DescribeCloudNativeAPIGatewayLLMModelServices 接口获取。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

type DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID。可通过 DescribeCloudNativeAPIGateways 接口获取。</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型。取值：</p><ul><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源 ID。模型 API 可通过 DescribeCloudNativeAPIGatewayLLMModelAPIs 接口获取，模型服务可通过 DescribeCloudNativeAPIGatewayLLMModelServices 接口获取。</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`
}

func (r *DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMParamRewritesV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams struct {
	// <p>查询结果。未配置或配置不可读时不返回该字段。资源上仍是旧结构时，本次响应会转换成有序规则，不会改写已保存的配置。</p>
	Result *AIGWLLMParamRewriteConfigV2 `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMParamRewritesV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageListRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询起始时间戳</p><p>单位：秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间戳</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度。枚举值：</p><ul><li>SecretKey：密钥</li><li>Model：模型</li><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li><li>Consumer：消费者</li><li>ConsumerGroup：消费者组（组织节点）</li></ul><p>网关版本不低于 3.9.8 时，ConsumerGroup 表示消费者组（组织节点），按请求发生时的组织归属查询，包含节点自身及全部下属，仅支持 CLS。更早版本的 ConsumerGroup 保留原消费者组查询。OrganizationNode 已移除，传入返回 InvalidParameterValue。</p><p>可选，未传时按消费者与模型服务二维聚合。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>传入 Dimension 时支持：SecretKeyId、SecretKeyName、ModelName、ModelAPIId、ModelAPIName、ModelServiceId、ModelServiceName、ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName。</p><p>网关版本不低于 3.9.8 时，所有支持的 Dimension（包括可选 Dimension 未传）均支持 ConsumerGroupId、ConsumerGroupName，按请求发生时的消费者组及全部下属归属筛选历史日志，仅支持 CLS；不按当前组成员重算历史。ConsumerGroupId 必须为 UUID，允许显式查询已删除节点历史；ConsumerGroupName 从 Kong CP 当前目录按名称子串解析，包含同步、自定义、禁用及保留中的软删节点。同名节点保留各自身份。OrganizationNodeId / OrganizationNodeName 已移除，旧名称返回 InvalidParameterValue。</p><p>最多 10 项，Name 不重复；新版组筛选的每项 Values 为 1～50 个非空字符串，同项多个值为 OR。名称无匹配返回空结果。</p><p>未传 Dimension 时支持 ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName、ModelServiceId、ModelServiceName；新版组筛选同样走历史归属。更早版本保留原筛选及当前成员算法。</p><p>Dimension=ConsumerGroup 时，组 ID 与名称对候选节点求交，名称展开数量不限 50 个；请求 Values 仍最多 50 个。其他维度按历史日志条件 AND，同一请求只计一次，名称展开每项最多 50 个节点，超过返回 InvalidParameterValue。</p><p>未传 Dimension 时也按日志条件 AND，名称展开每项最多 50 个节点。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页条件，每页条数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页条件，分页偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询起始时间戳</p><p>单位：秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间戳</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度。枚举值：</p><ul><li>SecretKey：密钥</li><li>Model：模型</li><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li><li>Consumer：消费者</li><li>ConsumerGroup：消费者组（组织节点）</li></ul><p>网关版本不低于 3.9.8 时，ConsumerGroup 表示消费者组（组织节点），按请求发生时的组织归属查询，包含节点自身及全部下属，仅支持 CLS。更早版本的 ConsumerGroup 保留原消费者组查询。OrganizationNode 已移除，传入返回 InvalidParameterValue。</p><p>可选，未传时按消费者与模型服务二维聚合。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>传入 Dimension 时支持：SecretKeyId、SecretKeyName、ModelName、ModelAPIId、ModelAPIName、ModelServiceId、ModelServiceName、ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName。</p><p>网关版本不低于 3.9.8 时，所有支持的 Dimension（包括可选 Dimension 未传）均支持 ConsumerGroupId、ConsumerGroupName，按请求发生时的消费者组及全部下属归属筛选历史日志，仅支持 CLS；不按当前组成员重算历史。ConsumerGroupId 必须为 UUID，允许显式查询已删除节点历史；ConsumerGroupName 从 Kong CP 当前目录按名称子串解析，包含同步、自定义、禁用及保留中的软删节点。同名节点保留各自身份。OrganizationNodeId / OrganizationNodeName 已移除，旧名称返回 InvalidParameterValue。</p><p>最多 10 项，Name 不重复；新版组筛选的每项 Values 为 1～50 个非空字符串，同项多个值为 OR。名称无匹配返回空结果。</p><p>未传 Dimension 时支持 ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName、ModelServiceId、ModelServiceName；新版组筛选同样走历史归属。更早版本保留原筛选及当前成员算法。</p><p>Dimension=ConsumerGroup 时，组 ID 与名称对候选节点求交，名称展开数量不限 50 个；请求 Values 仍最多 50 个。其他维度按历史日志条件 AND，同一请求只计一次，名称展开每项最多 50 个节点，超过返回 InvalidParameterValue。</p><p>未传 Dimension 时也按日志条件 AND，名称展开每项最多 50 个节点。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`

	// <p>分页条件，每页条数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页条件，分页偏移量</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Dimension")
	delete(f, "Filters")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMTokenUsageListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageListResponseParams struct {
	// <p>查询Token用量明细结果</p>
	Result *AIGWLLMTokenUsageListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询开始时间戳</p><p>单位：秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间戳</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度。枚举值：</p><ul><li>SecretKey：密钥</li><li>Model：模型</li><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li><li>Consumer：消费者</li><li>ConsumerGroup：消费者组（组织节点）</li></ul><p>网关版本不低于 3.9.8 时，ConsumerGroup 表示消费者组（组织节点），按请求发生时的组织归属查询，包含节点自身及全部下属，仅支持 CLS。更早版本的 ConsumerGroup 保留原消费者组查询。OrganizationNode 已移除，传入返回 InvalidParameterValue。</p><p>可选，未传时保留原汇总及 TopConsumers；传入时 TopConsumers 为 []。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>传入 Dimension 时支持：SecretKeyId、SecretKeyName、ModelName、ModelAPIId、ModelAPIName、ModelServiceId、ModelServiceName、ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName。</p><p>网关版本不低于 3.9.8 时，所有支持的 Dimension（包括可选 Dimension 未传）均支持 ConsumerGroupId、ConsumerGroupName，按请求发生时的消费者组及全部下属归属筛选历史日志，仅支持 CLS；不按当前组成员重算历史。ConsumerGroupId 必须为 UUID，允许显式查询已删除节点历史；ConsumerGroupName 从 Kong CP 当前目录按名称子串解析，包含同步、自定义、禁用及保留中的软删节点。同名节点保留各自身份。OrganizationNodeId / OrganizationNodeName 已移除，旧名称返回 InvalidParameterValue。</p><p>最多 10 项，Name 不重复；新版组筛选的每项 Values 为 1～50 个非空字符串，同项多个值为 OR。名称无匹配返回空结果。</p><p>未传 Dimension 时支持 ConsumerId、ConsumerGroupId、ConsumerGroupName；更早版本该模式仍仅支持 ConsumerId、ConsumerGroupId。更早版本组筛选保留当前成员算法。</p><p>组 ID 与组名称分别生成历史日志条件并做 AND；日志同时属于不同组时仍可匹配，不能预先对节点 ID 求交。同一请求只计一次。每个名称筛选最多展开 50 个节点，超过返回 InvalidParameterValue。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>查询开始时间戳</p><p>单位：秒</p>
	StartTime *int64 `json:"StartTime,omitnil,omitempty" name:"StartTime"`

	// <p>查询结束时间戳</p><p>单位：秒</p>
	EndTime *int64 `json:"EndTime,omitnil,omitempty" name:"EndTime"`

	// <p>聚合维度。枚举值：</p><ul><li>SecretKey：密钥</li><li>Model：模型</li><li>ModelAPI：模型 API</li><li>ModelService：模型服务</li><li>Consumer：消费者</li><li>ConsumerGroup：消费者组（组织节点）</li></ul><p>网关版本不低于 3.9.8 时，ConsumerGroup 表示消费者组（组织节点），按请求发生时的组织归属查询，包含节点自身及全部下属，仅支持 CLS。更早版本的 ConsumerGroup 保留原消费者组查询。OrganizationNode 已移除，传入返回 InvalidParameterValue。</p><p>可选，未传时保留原汇总及 TopConsumers；传入时 TopConsumers 为 []。</p>
	Dimension *string `json:"Dimension,omitnil,omitempty" name:"Dimension"`

	// <p>传入 Dimension 时支持：SecretKeyId、SecretKeyName、ModelName、ModelAPIId、ModelAPIName、ModelServiceId、ModelServiceName、ConsumerId、ConsumerName、ConsumerGroupId、ConsumerGroupName。</p><p>网关版本不低于 3.9.8 时，所有支持的 Dimension（包括可选 Dimension 未传）均支持 ConsumerGroupId、ConsumerGroupName，按请求发生时的消费者组及全部下属归属筛选历史日志，仅支持 CLS；不按当前组成员重算历史。ConsumerGroupId 必须为 UUID，允许显式查询已删除节点历史；ConsumerGroupName 从 Kong CP 当前目录按名称子串解析，包含同步、自定义、禁用及保留中的软删节点。同名节点保留各自身份。OrganizationNodeId / OrganizationNodeName 已移除，旧名称返回 InvalidParameterValue。</p><p>最多 10 项，Name 不重复；新版组筛选的每项 Values 为 1～50 个非空字符串，同项多个值为 OR。名称无匹配返回空结果。</p><p>未传 Dimension 时支持 ConsumerId、ConsumerGroupId、ConsumerGroupName；更早版本该模式仍仅支持 ConsumerId、ConsumerGroupId。更早版本组筛选保留当前成员算法。</p><p>组 ID 与组名称分别生成历史日志条件并做 AND；日志同时属于不同组时仍可匹配，不能预先对节点 ID 求交。同一请求只计一次。每个名称筛选最多展开 50 个节点，超过返回 InvalidParameterValue。</p>
	Filters []*Filter `json:"Filters,omitnil,omitempty" name:"Filters"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "StartTime")
	delete(f, "EndTime")
	delete(f, "Dimension")
	delete(f, "Filters")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponseParams struct {
	// <p>请求结果</p>
	Result *AIGWLLMTokenUsageStatisticsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayLLMTokenUsageStatisticsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPRouteListRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>分页限制</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayMCPRouteListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>分页限制</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayMCPRouteListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPRouteListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPRouteListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPRouteListResponseParams struct {
	// <p>路由列表信息</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *AIGWMCPRouteListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPRouteListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPRouteListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPRouteListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPRouteListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerACLRequestParams struct {
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerACLResponseParams struct {
	// <p>MCP 服务 ACL 列表结果</p>
	Result *AIGWMCPServerACLResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerACLResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerACLResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerAuthRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams struct {
	// <p>MCP服务认证查询结果</p>
	Result *AIGWMCPServerAuthResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerAuthResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerAuthResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerListRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>密钥凭证ID</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type DescribeCloudNativeAPIGatewayMCPServerListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>密钥凭证ID</p>
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerListResponseParams struct {
	// <p>MCP Server 列表结果</p>
	Result *AIGWMCPServerList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>云原生API网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

type DescribeCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>云原生API网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPServerResponseParams struct {
	// <p>mcp server详情</p>
	Result *AIGWMCPServer `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolACLListRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP 服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>搜索关键词</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

type DescribeCloudNativeAPIGatewayMCPToolACLListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP 服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>分页大小</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>搜索关键词</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolACLListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Keyword")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolACLListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolACLListResponseParams struct {
	// <p>MCP 服务 Tool ACL 列表结果</p>
	Result *AIGWMCPToolACLListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolACLListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolACLListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolACLListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolACLListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolGroupRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

type DescribeCloudNativeAPIGatewayMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams struct {
	// <p>MCP Tool Group的详情</p>
	Result *AIGWToolGroup `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolGroupResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>搜索的关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页参数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页参数</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>搜索的关键字</p>
	Keyword *string `json:"Keyword,omitnil,omitempty" name:"Keyword"`

	// <p>分页参数</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页参数</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "Keyword")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolGroupToolListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponseParams struct {
	// <p>查询结果</p>
	Result *AIGWToolGroupToolListResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolGroupToolListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolImportTaskRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

type DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolImportTaskRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolImportTaskResponseParams struct {
	// <p>导入任务的进度</p>
	Result *CNAPIGwMCPToolImportTaskResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolImportTaskResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolListRequestParams struct {
	// <p>实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>条数</p><p>取值范围：[1, 100]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>开始位置</p><p>取值范围：[1, 100000]</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤Tool类型（不传为不过滤）</p><p>枚举值：</p><ul><li>DB： 数据库表映射</li><li>HTTP： 其余</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

type DescribeCloudNativeAPIGatewayMCPToolListRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>条数</p><p>取值范围：[1, 100]</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>开始位置</p><p>取值范围：[1, 100000]</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`

	// <p>过滤Tool类型（不传为不过滤）</p><p>枚举值：</p><ul><li>DB： 数据库表映射</li><li>HTTP： 其余</li></ul>
	Type *string `json:"Type,omitnil,omitempty" name:"Type"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Limit")
	delete(f, "Offset")
	delete(f, "Type")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolListResponseParams struct {
	// <p>tool 列表</p>
	Result *CNAPIGwMCPToolList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type DescribeCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionListRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>分页查询limit</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionListRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>分页查询limit</p>
	Limit *uint64 `json:"Limit,omitnil,omitempty" name:"Limit"`

	// <p>分页查询偏移</p>
	Offset *uint64 `json:"Offset,omitnil,omitempty" name:"Offset"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "Limit")
	delete(f, "Offset")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolVersionListRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionListResponseParams struct {
	// <p>tool版本列表</p>
	Result *AIGWMCPToolVersionList `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionListResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolVersionListResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionListResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>tool版本id</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>tool版本id</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>tool版本的json snapshot</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolsFromFileRequestParams struct {
	// <p>OpenAPI文件内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>文件内容格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

type DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest struct {
	*tchttp.BaseRequest
	
	// <p>OpenAPI文件内容</p>
	Content *string `json:"Content,omitnil,omitempty" name:"Content"`

	// <p>文件内容格式</p>
	Format *string `json:"Format,omitnil,omitempty" name:"Format"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "Content")
	delete(f, "Format")
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "DescribeCloudNativeAPIGatewayMCPToolsFromFileRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type DescribeCloudNativeAPIGatewayMCPToolsFromFileResponseParams struct {
	// <p>解析结果</p>
	Result *CNAPIGwParseMCPToolsResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse struct {
	*tchttp.BaseResponse
	Response *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponseParams `json:"Response"`
}

func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *DescribeCloudNativeAPIGatewayMCPToolsFromFileResponse) FromJsonString(s string) error {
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

type DescribeKongIpRestrictionResult struct {
	// cidr｜ip
	// 注意：此字段可能返回 null，表示取不到有效值。
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`

	// 是否启用插件
	// 注意：此字段可能返回 null，表示取不到有效值。
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// 访问控制类型：whiteList｜blackList
	// 注意：此字段可能返回 null，表示取不到有效值。
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// 路由或服务的id
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// 访问控制插件绑定的资源类型：route | service
	// 注意：此字段可能返回 null，表示取不到有效值。
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`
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

type Filter struct {
	// <p>过滤参数名</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>过滤参数值</p>
	Values []*string `json:"Values,omitnil,omitempty" name:"Values"`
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

type KeyValue struct {
	// 条件的Key
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 条件的Value
	Value *string `json:"Value,omitnil,omitempty" name:"Value"`
}

type KongCertificate struct {
	// 证书预览信息
	Cert *KongCertificatesPreview `json:"Cert,omitnil,omitempty" name:"Cert"`
}

type KongCertificatesList struct {
	// <p>证书列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	CertificatesList []*KongCertificatesPreview `json:"CertificatesList,omitnil,omitempty" name:"CertificatesList"`

	// <p>证书列表总数</p>
	Total *int64 `json:"Total,omitnil,omitempty" name:"Total"`

	// <p>分页</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	//
	// Deprecated: Pages is deprecated.
	Pages *int64 `json:"Pages,omitnil,omitempty" name:"Pages"`
}

type KongCertificatesPreview struct {
	// <p>绑定的域名</p>
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// <p>ssl平台证书Id</p>
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// <p>证书来源：native(kong自定义证书)<br>                    ssl(ssl平台证书)</p>
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`

	// <p>证书上传时间</p>
	CreateTime *string `json:"CreateTime,omitnil,omitempty" name:"CreateTime"`

	// <p>证书pem格式</p>
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// <p>证书过期时间</p>
	ExpireTime *string `json:"ExpireTime,omitnil,omitempty" name:"ExpireTime"`

	// <p>证书预览ID</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>证书签发时间</p>
	IssueTime *string `json:"IssueTime,omitnil,omitempty" name:"IssueTime"`

	// <p>证书私钥</p>
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// <p>证书名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>证书状态：expired(已过期)<br>                   active(生效中)</p>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>证书类型</p><p>枚举值：</p><ul><li>SVR： 服务证书</li><li>CA： CA证书</li></ul>
	CertType *string `json:"CertType,omitnil,omitempty" name:"CertType"`

	// <p>证书用途</p><p>枚举值：</p><ul><li>SERVER： 用作服务端证书</li><li>CLIENT： 用作客户端证书</li></ul><p>默认值：SERVER</p>
	CertUsage *string `json:"CertUsage,omitnil,omitempty" name:"CertUsage"`

	// <p>证书被引用的次数</p>
	ReferCount *uint64 `json:"ReferCount,omitnil,omitempty" name:"ReferCount"`
}

type KongRoutePreview struct {
	// <p>服务ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>服务名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>请求方法列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路由Paths列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Paths []*string `json:"Paths,omitnil,omitempty" name:"Paths"`

	// <p>路由Hosts列表</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Hosts []*string `json:"Hosts,omitnil,omitempty" name:"Hosts"`

	// <p>协议列表</p>
	Protocols []*string `json:"Protocols,omitnil,omitempty" name:"Protocols"`

	// <p>是否保留Host头</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>HTTPS重定向状态码</p>
	HttpsRedirectStatusCode *int64 `json:"HttpsRedirectStatusCode,omitnil,omitempty" name:"HttpsRedirectStatusCode"`

	// <p>是否去除路径前缀</p>
	StripPath *bool `json:"StripPath,omitnil,omitempty" name:"StripPath"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>强制转换 https</p>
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

	// <p>超时时间，单位ms</p>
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

type KongServicePreview struct {
	// <p>服务ID</p>
	ID *string `json:"ID,omitnil,omitempty" name:"ID"`

	// <p>创建时间</p>
	CreatedTime *string `json:"CreatedTime,omitnil,omitempty" name:"CreatedTime"`

	// <p>是否可编辑</p>
	Editable *bool `json:"Editable,omitnil,omitempty" name:"Editable"`

	// <p>服务名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>请求路径</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>后端配置</p>
	UpstreamInfo *KongUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>后端类型</p>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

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

	// <p>路由总数</p>
	RouteTotalCount *int64 `json:"RouteTotalCount,omitnil,omitempty" name:"RouteTotalCount"`

	// <p>是否还有更多路由</p>
	RouteHasMore *bool `json:"RouteHasMore,omitnil,omitempty" name:"RouteHasMore"`

	// <p>路由列表</p>
	Routes []*KongRoutePreview `json:"Routes,omitnil,omitempty" name:"Routes"`
}

type KongServiceWithRoutes struct {
	// 服务及路由列表
	ServiceList []*KongServiceRoute `json:"ServiceList,omitnil,omitempty" name:"ServiceList"`

	// 总数
	TotalCount *int64 `json:"TotalCount,omitnil,omitempty" name:"TotalCount"`
}

type KongTarget struct {
	// <p>目标主机地址</p>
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

	// <p>CVM弹性伸缩组端口</p>
	AutoScalingCvmPort *uint64 `json:"AutoScalingCvmPort,omitnil,omitempty" name:"AutoScalingCvmPort"`

	// <p>CVM 弹性伸缩组 ID，仅 UpstreamType 为 IPList 时有效。可通过弹性伸缩控制台或 DescribeAutoScalingGroups 获取，且伸缩组 VPC 须与网关 VPC 一致。</p>
	AutoScalingGroupID *string `json:"AutoScalingGroupID,omitnil,omitempty" name:"AutoScalingGroupID"`

	// <p>CVM弹性伸缩组生命周期挂钩状态</p>
	AutoScalingHookStatus *string `json:"AutoScalingHookStatus,omitnil,omitempty" name:"AutoScalingHookStatus"`

	// <p>CVM弹性伸缩组使用的CVM TAT命令状态</p>
	AutoScalingTatCmdStatus *string `json:"AutoScalingTatCmdStatus,omitnil,omitempty" name:"AutoScalingTatCmdStatus"`

	// <p>upstream健康状态HEALTHY（健康）, UNHEALTHY（异常）, HEALTHCHECKS_OFF（未开启）和NONE（不支持健康检查）</p>
	HealthStatus *string `json:"HealthStatus,omitnil,omitempty" name:"HealthStatus"`

	// <p>IP或域名</p>
	Host *string `json:"Host,omitnil,omitempty" name:"Host"`

	// <p>命名空间</p>
	Namespace *string `json:"Namespace,omitnil,omitempty" name:"Namespace"`

	// <p>端口</p>
	Port *int64 `json:"Port,omitnil,omitempty" name:"Port"`

	// <p>精确的服务来源类型，新建服务来源时候传入的类型</p>
	RealSourceType *string `json:"RealSourceType,omitnil,omitempty" name:"RealSourceType"`

	// <p>云函数是否开启CAM鉴权，不填时默认为开启(true)</p>
	ScfCamAuthEnable *bool `json:"ScfCamAuthEnable,omitnil,omitempty" name:"ScfCamAuthEnable"`

	// <p>云函数是否开启Base64编码，默认为false</p>
	ScfIsBase64Encoded *bool `json:"ScfIsBase64Encoded,omitnil,omitempty" name:"ScfIsBase64Encoded"`

	// <p>云函数是否开启响应集成，默认为false</p>
	ScfIsIntegratedResponse *bool `json:"ScfIsIntegratedResponse,omitnil,omitempty" name:"ScfIsIntegratedResponse"`

	// <p>SCF函数名</p>
	ScfLambdaName *string `json:"ScfLambdaName,omitnil,omitempty" name:"ScfLambdaName"`

	// <p>SCF函数版本</p>
	ScfLambdaQualifier *string `json:"ScfLambdaQualifier,omitnil,omitempty" name:"ScfLambdaQualifier"`

	// <p>SCF函数命名空间</p>
	ScfNamespace *string `json:"ScfNamespace,omitnil,omitempty" name:"ScfNamespace"`

	// <p>SCF函数类型</p>
	ScfType *string `json:"ScfType,omitnil,omitempty" name:"ScfType"`

	// <p>服务（注册中心或Kubernetes中的服务）名字</p>
	ServiceName *string `json:"ServiceName,omitnil,omitempty" name:"ServiceName"`

	// <p>冷启动时间，单位秒</p>
	SlowStart *int64 `json:"SlowStart,omitnil,omitempty" name:"SlowStart"`

	// <p>服务来源 ID。可通过 DescribeNativeGatewayServiceSources（查询网关服务来源实例列表）获取，或在控制台查看。</p>
	SourceID *string `json:"SourceID,omitnil,omitempty" name:"SourceID"`

	// <p>服务来源的名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>服务来源类型</p>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>服务后端类型是IPList时提供</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Targets []*KongTarget `json:"Targets,omitnil,omitempty" name:"Targets"`
}

type KongUserTagKV struct {
	// <p>标签 ID</p>
	TagId *uint64 `json:"TagId,omitnil,omitempty" name:"TagId"`

	// <p>标签 Key</p>
	TagKey *string `json:"TagKey,omitnil,omitempty" name:"TagKey"`

	// <p>标签 Value</p>
	TagValue *string `json:"TagValue,omitnil,omitempty" name:"TagValue"`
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

type ListFilter struct {
	// 过滤字段
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 过滤值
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
type ModifyAIGWLLMModelAPIIPRestrictionRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>是否启用 IP 黑白名单。省略时默认启用；传 false 表示关闭。启用时须同时传入 RestrictionType 和 AddressList。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>限制类型</p><p>枚举值：</p><ul><li>whiteList： 白名单</li><li>blackList： 黑名单</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>IP 或 CIDR 列表，每项须为合法 IP/CIDR（支持 IPv4/IPv6），长度 [1,400]</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

type ModifyAIGWLLMModelAPIIPRestrictionRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型 API ID</p>
	ModelAPIId *string `json:"ModelAPIId,omitnil,omitempty" name:"ModelAPIId"`

	// <p>是否启用 IP 黑白名单。省略时默认启用；传 false 表示关闭。启用时须同时传入 RestrictionType 和 AddressList。</p>
	Enable *bool `json:"Enable,omitnil,omitempty" name:"Enable"`

	// <p>限制类型</p><p>枚举值：</p><ul><li>whiteList： 白名单</li><li>blackList： 黑名单</li></ul>
	RestrictionType *string `json:"RestrictionType,omitnil,omitempty" name:"RestrictionType"`

	// <p>IP 或 CIDR 列表，每项须为合法 IP/CIDR（支持 IPv4/IPv6），长度 [1,400]</p>
	AddressList []*string `json:"AddressList,omitnil,omitempty" name:"AddressList"`
}

func (r *ModifyAIGWLLMModelAPIIPRestrictionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWLLMModelAPIIPRestrictionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ModelAPIId")
	delete(f, "Enable")
	delete(f, "RestrictionType")
	delete(f, "AddressList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWLLMModelAPIIPRestrictionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWLLMModelAPIIPRestrictionResponseParams struct {
	// <p>结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWLLMModelAPIIPRestrictionResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWLLMModelAPIIPRestrictionResponseParams `json:"Response"`
}

func (r *ModifyAIGWLLMModelAPIIPRestrictionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWLLMModelAPIIPRestrictionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWMAGRequestParams struct {
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型名称列表</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>MAG描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

type ModifyAIGWMAGRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MAG ID</p>
	MagId *string `json:"MagId,omitnil,omitempty" name:"MagId"`

	// <p>MAG名称</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>模型名称列表</p>
	ModelNames []*string `json:"ModelNames,omitnil,omitempty" name:"ModelNames"`

	// <p>MAG描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>模型和供应商明细</p>
	AllowedModels []*AIGWAllowedModel `json:"AllowedModels,omitnil,omitempty" name:"AllowedModels"`
}

func (r *ModifyAIGWMAGRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWMAGRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MagId")
	delete(f, "Name")
	delete(f, "ModelNames")
	delete(f, "Description")
	delete(f, "AllowedModels")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyAIGWMAGRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyAIGWMAGResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyAIGWMAGResponse struct {
	*tchttp.BaseResponse
	Response *ModifyAIGWMAGResponseParams `json:"Response"`
}

func (r *ModifyAIGWMAGResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyAIGWMAGResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIQuotaRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： token 数</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期单位</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>某资源的子资源范围</p><p>枚举值：</p><ul><li>All： 某资源的全部子资源</li><li>Specified： 某资源的指定子资源</li></ul><p>默认值：All</p><p>Scope 切换时必传（All / Specified）；不传表示不切换</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>资源名称</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>子资源信息</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>超量百分比，仅 Consumer 开启 SetExceedPercentage 时设置，范围 1～100；ConsumerGroup 不支持超量百分比。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`
}

type ModifyCloudNativeAPIGatewayAIQuotaRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>配额id</p>
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>配额类型</p><p>枚举值：</p><ul><li>RequestCount： 请求数</li><li>TotalToken： token 数</li><li>Cost： 成本</li></ul>
	QuotaType *string `json:"QuotaType,omitnil,omitempty" name:"QuotaType"`

	// <p>配额周期单位</p><p>枚举值：</p><ul><li>Day： 天</li><li>Week： 周</li><li>Month： 月</li></ul>
	PeriodUnit *string `json:"PeriodUnit,omitnil,omitempty" name:"PeriodUnit"`

	// <p>配额</p>
	QuotaLimit *uint64 `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>启用</p>
	Enabled *bool `json:"Enabled,omitnil,omitempty" name:"Enabled"`

	// <p>配额超限行为</p><p>枚举值：</p><ul><li>Reject： 拒绝请求</li><li>AllowOverage： 允许超支</li></ul>
	ExceedAction *string `json:"ExceedAction,omitnil,omitempty" name:"ExceedAction"`

	// <p>缓存是否计入</p>
	CacheHitStat *string `json:"CacheHitStat,omitnil,omitempty" name:"CacheHitStat"`

	// <p>某资源的子资源范围</p><p>枚举值：</p><ul><li>All： 某资源的全部子资源</li><li>Specified： 某资源的指定子资源</li></ul><p>默认值：All</p><p>Scope 切换时必传（All / Specified）；不传表示不切换</p>
	Scope *string `json:"Scope,omitnil,omitempty" name:"Scope"`

	// <p>资源名称</p><p>枚举值：</p><ul><li>ModelService： 模型服务</li></ul>
	SubResourceType *string `json:"SubResourceType,omitnil,omitempty" name:"SubResourceType"`

	// <p>子资源信息</p>
	SubResources []*AIGWQuotaSubItem `json:"SubResources,omitnil,omitempty" name:"SubResources"`

	// <p>是否设置超量百分比，仅 Consumer 的 AllowOverage 场景可用；ConsumerGroup 必须为 false。</p>
	SetExceedPercentage *bool `json:"SetExceedPercentage,omitnil,omitempty" name:"SetExceedPercentage"`

	// <p>超量百分比，仅 Consumer 开启 SetExceedPercentage 时设置，范围 1～100；ConsumerGroup 不支持超量百分比。</p>
	ExceedPercentage *uint64 `json:"ExceedPercentage,omitnil,omitempty" name:"ExceedPercentage"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverEnabled *bool `json:"QuotaCarryOverEnabled,omitnil,omitempty" name:"QuotaCarryOverEnabled"`

	// <p>月度结转开关，默认 false。仅 PeriodUnit=Month 且 ResourceType=Consumer 且 SubResourceType=ModelService 且 Scope=All 时允许传 true。</p>
	QuotaCarryOverLimit *uint64 `json:"QuotaCarryOverLimit,omitnil,omitempty" name:"QuotaCarryOverLimit"`
}

func (r *ModifyCloudNativeAPIGatewayAIQuotaRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIQuotaRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "QuotaType")
	delete(f, "PeriodUnit")
	delete(f, "QuotaLimit")
	delete(f, "Enabled")
	delete(f, "ExceedAction")
	delete(f, "CacheHitStat")
	delete(f, "Scope")
	delete(f, "SubResourceType")
	delete(f, "SubResources")
	delete(f, "SetExceedPercentage")
	delete(f, "ExceedPercentage")
	delete(f, "QuotaCarryOverEnabled")
	delete(f, "QuotaCarryOverLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayAIQuotaRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIQuotaResponseParams struct {
	// <p>修改配额响应结果</p>
	Result *AIGWModifyAIQuotaResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayAIQuotaResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayAIQuotaResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayAIQuotaResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIQuotaResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIServiceSourceRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务来源名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>服务来源类型</p><p>枚举值：</p><ul><li>Registry： 普通注册中心</li><li>MCPRegistry： MCP注册中心</li><li>DNS： 域名服务</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>服务来源id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>来源信息</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

type ModifyCloudNativeAPIGatewayAIServiceSourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>服务来源名字</p>
	SourceName *string `json:"SourceName,omitnil,omitempty" name:"SourceName"`

	// <p>服务来源类型</p><p>枚举值：</p><ul><li>Registry： 普通注册中心</li><li>MCPRegistry： MCP注册中心</li><li>DNS： 域名服务</li></ul>
	SourceType *string `json:"SourceType,omitnil,omitempty" name:"SourceType"`

	// <p>服务来源id</p>
	SourceId *string `json:"SourceId,omitnil,omitempty" name:"SourceId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>来源信息</p>
	SourceInfo *CNAPIGwAIServiceSourceInfo `json:"SourceInfo,omitnil,omitempty" name:"SourceInfo"`
}

func (r *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIServiceSourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "SourceName")
	delete(f, "SourceType")
	delete(f, "SourceId")
	delete(f, "Description")
	delete(f, "SourceInfo")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayAIServiceSourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayAIServiceSourceResponseParams struct {
	// <p>修改服务来源返回结果</p>
	Result *AIGWModifyAIServiceSourceResult `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayAIServiceSourceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayAIServiceSourceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayAIServiceSourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayAIServiceSourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayCertificateRequestParams struct {
	// 网关实例ID，格式如 gateway-xxxxxxxx。可通过DescribeCloudNativeAPIGateways接口获取。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书ID，用于唯一标识一个证书。可通过DescribeCloudNativeAPIGatewayCertificates接口获取。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// SSL平台证书ID，当CertSource为ssl时必填。可在SSL证书管理控制台获取证书ID。
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// 证书来源类型：
	// - ssl：SSL平台证书（默认值），需同时提供CertId
	// - native：自定义证书，需同时提供Key和Crt
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`

	// 证书PEM格式的公钥内容，当CertSource为native时必填。需包含完整的证书链（含BEGIN CERTIFICATE和END CERTIFICATE标记）。
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// 证书私钥内容，当CertSource为native时必填。需包含完整的私钥内容（含BEGIN PRIVATE KEY/END PRIVATE KEY或BEGIN RSA PRIVATE KEY/END RSA PRIVATE KEY标记）。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 绑定的域名列表（已废弃）。如需修改证书的绑定域名，请使用UpdateCloudNativeAPIGatewayCertificateInfo接口。
	//
	// Deprecated: BindDomains is deprecated.
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// 证书名称（已废弃）。如需修改证书名称，请使用UpdateCloudNativeAPIGatewayCertificateInfo接口。
	//
	// Deprecated: Name is deprecated.
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyCloudNativeAPIGatewayCertificateRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例ID，格式如 gateway-xxxxxxxx。可通过DescribeCloudNativeAPIGateways接口获取。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 证书ID，用于唯一标识一个证书。可通过DescribeCloudNativeAPIGatewayCertificates接口获取。
	Id *string `json:"Id,omitnil,omitempty" name:"Id"`

	// SSL平台证书ID，当CertSource为ssl时必填。可在SSL证书管理控制台获取证书ID。
	CertId *string `json:"CertId,omitnil,omitempty" name:"CertId"`

	// 证书来源类型：
	// - ssl：SSL平台证书（默认值），需同时提供CertId
	// - native：自定义证书，需同时提供Key和Crt
	CertSource *string `json:"CertSource,omitnil,omitempty" name:"CertSource"`

	// 证书PEM格式的公钥内容，当CertSource为native时必填。需包含完整的证书链（含BEGIN CERTIFICATE和END CERTIFICATE标记）。
	Crt *string `json:"Crt,omitnil,omitempty" name:"Crt"`

	// 证书私钥内容，当CertSource为native时必填。需包含完整的私钥内容（含BEGIN PRIVATE KEY/END PRIVATE KEY或BEGIN RSA PRIVATE KEY/END RSA PRIVATE KEY标记）。
	Key *string `json:"Key,omitnil,omitempty" name:"Key"`

	// 绑定的域名列表（已废弃）。如需修改证书的绑定域名，请使用UpdateCloudNativeAPIGatewayCertificateInfo接口。
	BindDomains []*string `json:"BindDomains,omitnil,omitempty" name:"BindDomains"`

	// 证书名称（已废弃）。如需修改证书名称，请使用UpdateCloudNativeAPIGatewayCertificateInfo接口。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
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
	delete(f, "CertId")
	delete(f, "CertSource")
	delete(f, "Crt")
	delete(f, "Key")
	delete(f, "BindDomains")
	delete(f, "Name")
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

	// <p>消费者优先级</p><p>枚举值：</p><ul><li>High： 高优</li><li>Medium： 中优</li><li>Low： 低优</li></ul>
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

	// <p>消费者优先级</p><p>枚举值：</p><ul><li>High： 高优</li><li>Medium： 中优</li><li>Low： 低优</li></ul>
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
type ModifyCloudNativeAPIGatewayLLMModelPriceRequestParams struct {
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型单价配置Id</p>
	//
	// Deprecated: Id is deprecated.
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型单价配置UUID</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>单价类型支持 Fixed、Tiered、TimeBased，多模态计价仅支持 Fixed。</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>计价单位支持 Per1KTokens、Per1MTokens、PerSecond、PerMinute、Per1KCharacters、Per10KCharacters、PerImage、PerRequest、PerCredit（按积分），新格式的所有计费项共用目录 PriceUnits 中的一个单位。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>货币单位，当前只支持CNY</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>模型命中缓存输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型阶梯价配置</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>模型供应商type</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>自定义模型供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>自定义供应商 ID。只有 provider- 前缀才绑定；不传或空串表示不绑定。其他取值忽略，不落库、不下发。</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>额外信息列表</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>分时段计费单价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计费为命中任一时段时的默认单价</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>已有多模态单价的模型场景，传入时须与原值一致。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>已有多模态单价绑定的目录 ID，传入时须与原值一致。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>已有多模态单价绑定的目录版本，传入时须与原值一致。</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>传入时用 1 至 256 个目录计费项完整替换原列表，序列化后最多 65535 字节。</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

type ModifyCloudNativeAPIGatewayLLMModelPriceRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>模型单价配置Id</p>
	Id *uint64 `json:"Id,omitnil,omitempty" name:"Id"`

	// <p>模型单价配置UUID</p>
	ModelPriceId *string `json:"ModelPriceId,omitnil,omitempty" name:"ModelPriceId"`

	// <p>模型输入单价</p>
	InputPrice *string `json:"InputPrice,omitnil,omitempty" name:"InputPrice"`

	// <p>模型输出单价</p>
	OutputPrice *string `json:"OutputPrice,omitnil,omitempty" name:"OutputPrice"`

	// <p>单价类型支持 Fixed、Tiered、TimeBased，多模态计价仅支持 Fixed。</p>
	PriceType *string `json:"PriceType,omitnil,omitempty" name:"PriceType"`

	// <p>计价单位支持 Per1KTokens、Per1MTokens、PerSecond、PerMinute、Per1KCharacters、Per10KCharacters、PerImage、PerRequest、PerCredit（按积分），新格式的所有计费项共用目录 PriceUnits 中的一个单位。</p>
	PriceUnit *string `json:"PriceUnit,omitnil,omitempty" name:"PriceUnit"`

	// <p>货币单位，当前只支持CNY</p><p>枚举值：</p><ul><li>CNY： 人民币</li></ul>
	Currency *string `json:"Currency,omitnil,omitempty" name:"Currency"`

	// <p>模型命中缓存输入单价</p>
	CachedInputPrice *string `json:"CachedInputPrice,omitnil,omitempty" name:"CachedInputPrice"`

	// <p>模型阶梯价配置</p>
	Tiers []*AIGWLLMModelPriceTier `json:"Tiers,omitnil,omitempty" name:"Tiers"`

	// <p>模型供应商type</p>
	Provider *string `json:"Provider,omitnil,omitempty" name:"Provider"`

	// <p>模型名称</p>
	ModelName *string `json:"ModelName,omitnil,omitempty" name:"ModelName"`

	// <p>自定义模型供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>自定义供应商 ID。只有 provider- 前缀才绑定；不传或空串表示不绑定。其他取值忽略，不落库、不下发。</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>额外信息列表</p>
	ExtParams []*KeyValue `json:"ExtParams,omitnil,omitempty" name:"ExtParams"`

	// <p>分时段计费单价配置</p>
	TimePeriods []*AIGWModelPriceTimePeriodItem `json:"TimePeriods,omitnil,omitempty" name:"TimePeriods"`

	// <p>分时段计费为命中任一时段时的默认单价</p>
	DefaultPrice *AIGWModelPriceDefaultPrice `json:"DefaultPrice,omitnil,omitempty" name:"DefaultPrice"`

	// <p>已有多模态单价的模型场景，传入时须与原值一致。</p>
	SceneType *string `json:"SceneType,omitnil,omitempty" name:"SceneType"`

	// <p>已有多模态单价绑定的目录 ID，传入时须与原值一致。</p>
	CatalogId *string `json:"CatalogId,omitnil,omitempty" name:"CatalogId"`

	// <p>已有多模态单价绑定的目录版本，传入时须与原值一致。</p>
	CatalogVersion *uint64 `json:"CatalogVersion,omitnil,omitempty" name:"CatalogVersion"`

	// <p>传入时用 1 至 256 个目录计费项完整替换原列表，序列化后最多 65535 字节。</p>
	PriceItems []*AIGWLLMModelPriceBillingItem `json:"PriceItems,omitnil,omitempty" name:"PriceItems"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelPriceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Id")
	delete(f, "ModelPriceId")
	delete(f, "InputPrice")
	delete(f, "OutputPrice")
	delete(f, "PriceType")
	delete(f, "PriceUnit")
	delete(f, "Currency")
	delete(f, "CachedInputPrice")
	delete(f, "Tiers")
	delete(f, "Provider")
	delete(f, "ModelName")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "ExtParams")
	delete(f, "TimePeriods")
	delete(f, "DefaultPrice")
	delete(f, "SceneType")
	delete(f, "CatalogId")
	delete(f, "CatalogVersion")
	delete(f, "PriceItems")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMModelPriceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMModelPriceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMModelPriceResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMModelPriceResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMModelPriceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMModelPriceResponse) FromJsonString(s string) error {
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

	// <p>连接超时时间取值范围：[1, 3600000]单位：毫秒默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数取值范围：[0, 5]单位：次默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式枚举值：FixedPath： 固定路径AutoConcat： 自动拼接</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>参数改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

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

	// <p>自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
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

	// <p>连接超时时间取值范围：[1, 3600000]单位：毫秒默认值：10000</p>
	ConnectTimeout *int64 `json:"ConnectTimeout,omitnil,omitempty" name:"ConnectTimeout"`

	// <p>写入超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	WriteTimeout *int64 `json:"WriteTimeout,omitnil,omitempty" name:"WriteTimeout"`

	// <p>读取超时时间取值范围：[1, 3600000]单位：毫秒默认值：60000</p>
	ReadTimeout *int64 `json:"ReadTimeout,omitnil,omitempty" name:"ReadTimeout"`

	// <p>重试次数取值范围：[0, 5]单位：次默认值：0</p>
	Retries *int64 `json:"Retries,omitnil,omitempty" name:"Retries"`

	// <p>路径拼接模式枚举值：FixedPath： 固定路径AutoConcat： 自动拼接</p>
	UpstreamUrlMode *string `json:"UpstreamUrlMode,omitnil,omitempty" name:"UpstreamUrlMode"`

	// <p>SNI</p>
	SNI *string `json:"SNI,omitnil,omitempty" name:"SNI"`

	// <p>模型服务级别的配额上限（RPM/TPM）。需要网关版本 ≥ 3.9.4。</p>
	QuotaLimit *AIGWLLMQuotaLimit `json:"QuotaLimit,omitnil,omitempty" name:"QuotaLimit"`

	// <p>标签</p>
	Tags []*string `json:"Tags,omitnil,omitempty" name:"Tags"`

	// <p>参数改写规则</p>
	ModelRewriteRules []*AIGWModelRewriteRule `json:"ModelRewriteRules,omitnil,omitempty" name:"ModelRewriteRules"`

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

	// <p>自定义供应商名称</p>
	CustomProviderName *string `json:"CustomProviderName,omitnil,omitempty" name:"CustomProviderName"`

	// <p>模型自定义供应商 ID</p>
	CustomProviderId *string `json:"CustomProviderId,omitnil,omitempty" name:"CustomProviderId"`

	// <p>负载均衡配置</p>
	LoadBalanceConfig *AIGWLoadBalanceConfig `json:"LoadBalanceConfig,omitnil,omitempty" name:"LoadBalanceConfig"`

	// <p>智能负载均衡配置</p>
	SmartBalance *AIGWSmartBalanceConfig `json:"SmartBalance,omitnil,omitempty" name:"SmartBalance"`

	// <p>内容长度限制配置</p>
	LengthLimitConfig *AIGWLengthLimitConfig `json:"LengthLimitConfig,omitnil,omitempty" name:"LengthLimitConfig"`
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
	delete(f, "ExternalInstanceId")
	delete(f, "ExtParams")
	delete(f, "KeyRotationEnabled")
	delete(f, "KeyRotationPeriodDays")
	delete(f, "SourceId")
	delete(f, "Namespace")
	delete(f, "ServiceName")
	delete(f, "Protocol")
	delete(f, "CustomProviderName")
	delete(f, "CustomProviderId")
	delete(f, "LoadBalanceConfig")
	delete(f, "SmartBalance")
	delete(f, "LengthLimitConfig")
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
type ModifyCloudNativeAPIGatewayLLMParamRewritesV2RequestParams struct {
	// <p>网关Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>参数改写配置</p>
	Config *AIGWLLMParamRewriteConfigV2 `json:"Config,omitnil,omitempty" name:"Config"`
}

type ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request struct {
	*tchttp.BaseRequest
	
	// <p>网关Id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// <p>资源Id</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>参数改写配置</p>
	Config *AIGWLLMParamRewriteConfigV2 `json:"Config,omitnil,omitempty" name:"Config"`
}

func (r *ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceId")
	delete(f, "Config")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayLLMParamRewritesV2Request has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayLLMParamRewritesV2ResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayLLMParamRewritesV2Response) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header 匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>匹配规则</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>路由优先级</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

type ModifyCloudNativeAPIGatewayMCPRouteRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>Route ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>Header 匹配规则</p>
	HeaderMatch []*AIGWHeaderRule `json:"HeaderMatch,omitnil,omitempty" name:"HeaderMatch"`

	// <p>http method</p>
	Methods []*string `json:"Methods,omitnil,omitempty" name:"Methods"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>匹配规则</p><p>枚举值：</p><ul><li>Exact： 精确</li><li>Prefix： 前缀</li><li>Regex： 正则</li></ul>
	PathMatchType *string `json:"PathMatchType,omitnil,omitempty" name:"PathMatchType"`

	// <p>路由优先级</p>
	Priority *uint64 `json:"Priority,omitnil,omitempty" name:"Priority"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	delete(f, "Description")
	delete(f, "HeaderMatch")
	delete(f, "Methods")
	delete(f, "Path")
	delete(f, "PathMatchType")
	delete(f, "Priority")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPRouteRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPRouteResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPRouteResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteStatusRequestParams struct {
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>启用/禁用状态</p><p>枚举值：</p><ul><li>Enabled： 启用</li><li>Disabled： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCloudNativeAPIGatewayMCPRouteStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>路由ID</p>
	RouteId *string `json:"RouteId,omitnil,omitempty" name:"RouteId"`

	// <p>MCP Server ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>启用/禁用状态</p><p>枚举值：</p><ul><li>Enabled： 启用</li><li>Disabled： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "RouteId")
	delete(f, "ServerId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPRouteStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPRouteStatusResponseParams struct {
	// <p>操作结果</p>
	// 注意：此字段可能返回 null，表示取不到有效值。
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPRouteStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPRouteStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPRouteStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerACLRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>ACL类型</p><p>枚举值：</p><ul><li>None： 不开启</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul><p>默认值：None</p>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>需要关联的消费者ID列表</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>需要关联的消费者组ID列表</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

type ModifyCloudNativeAPIGatewayMCPServerACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>ACL类型</p><p>枚举值：</p><ul><li>None： 不开启</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul><p>默认值：None</p>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>需要关联的消费者ID列表</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>需要关联的消费者组ID列表</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ACLType")
	delete(f, "ACLConsumerIds")
	delete(f, "ACLConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerACLResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerACLResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerACLResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerAuthRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>认证类型</p><p>枚举值：</p><ul><li>None： 无认证</li><li>ApiKey： API Key认证</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT认证配置</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth认证配置</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC认证配置</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

type ModifyCloudNativeAPIGatewayMCPServerAuthRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>认证类型</p><p>枚举值：</p><ul><li>None： 无认证</li><li>ApiKey： API Key认证</li></ul>
	AuthType *string `json:"AuthType,omitnil,omitempty" name:"AuthType"`

	// <p>JWT认证配置</p>
	JWTAuthConfig *AIGWJWTAuthPluginConfig `json:"JWTAuthConfig,omitnil,omitempty" name:"JWTAuthConfig"`

	// <p>OAuth认证配置</p>
	OAuthAuthConfig *AIGWOAuthAuthPluginConfig `json:"OAuthAuthConfig,omitnil,omitempty" name:"OAuthAuthConfig"`

	// <p>OIDC认证配置</p>
	OIDCAuthConfig *AIGWOIDCAuthPluginConfig `json:"OIDCAuthConfig,omitnil,omitempty" name:"OIDCAuthConfig"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerAuthRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "AuthType")
	delete(f, "JWTAuthConfig")
	delete(f, "OAuthAuthConfig")
	delete(f, "OIDCAuthConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerAuthRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerAuthResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerAuthResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerAuthResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerAuthResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>后端类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Registry： 普通注册中心</li><li>HostIP： 域名或ip</li><li>VirtualMCPServer： 虚拟MCPServer</li><li>DNS： 私有域名</li><li>Kubernetes： Kubernetes服务</li><li>Database： 数据库</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>超时时间，单位ms，最大60000</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>重试次数，最大3次</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>注册中心来源信息</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>会话配置</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>日志配置</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>服务级参数改写配置</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Rest2MCP类型服务，响应格式</p><p>枚举值：</p><ul><li>application/json： json格式</li><li>text/event-stream： 流式传输</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>数据库映射配置</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

type ModifyCloudNativeAPIGatewayMCPServerRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>展示名字</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>服务 id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>后端类型</p><p>枚举值：</p><ul><li>MCPRegistry： mcp 注册中心</li><li>Registry： 普通注册中心</li><li>HostIP： 域名或ip</li><li>VirtualMCPServer： 虚拟MCPServer</li><li>DNS： 私有域名</li><li>Kubernetes： Kubernetes服务</li><li>Database： 数据库</li></ul>
	UpstreamType *string `json:"UpstreamType,omitnil,omitempty" name:"UpstreamType"`

	// <p>超时时间，单位ms，最大60000</p>
	Timeout *uint64 `json:"Timeout,omitnil,omitempty" name:"Timeout"`

	// <p>重试次数，最大3次</p>
	RetryCount *uint64 `json:"RetryCount,omitnil,omitempty" name:"RetryCount"`

	// <p>注册中心来源信息</p>
	UpstreamInfo *AIGWMCPUpstreamInfo `json:"UpstreamInfo,omitnil,omitempty" name:"UpstreamInfo"`

	// <p>会话配置</p>
	SessionConfig *AIGWMCPSessionConfig `json:"SessionConfig,omitnil,omitempty" name:"SessionConfig"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>是否启用健康检查</p>
	EnableHealthCheck *bool `json:"EnableHealthCheck,omitnil,omitempty" name:"EnableHealthCheck"`

	// <p>健康检查配置</p>
	HealthCheck *AIGWHealthCheckSetting `json:"HealthCheck,omitnil,omitempty" name:"HealthCheck"`

	// <p>是否开启保留原Host功能</p>
	PreserveHost *bool `json:"PreserveHost,omitnil,omitempty" name:"PreserveHost"`

	// <p>日志配置</p>
	LogConfig *AIGWLogConfig `json:"LogConfig,omitnil,omitempty" name:"LogConfig"`

	// <p>服务级参数改写配置</p>
	ParamRewriteConfig *AIGWMCPServerParamRewriteConfig `json:"ParamRewriteConfig,omitnil,omitempty" name:"ParamRewriteConfig"`

	// <p>Rest2MCP类型服务，响应格式</p><p>枚举值：</p><ul><li>application/json： json格式</li><li>text/event-stream： 流式传输</li></ul>
	ResponseContentType *string `json:"ResponseContentType,omitnil,omitempty" name:"ResponseContentType"`

	// <p>数据库映射配置</p>
	MappingConfig *AIGWDBMappingConfig `json:"MappingConfig,omitnil,omitempty" name:"MappingConfig"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "DisplayName")
	delete(f, "ServerId")
	delete(f, "UpstreamType")
	delete(f, "Timeout")
	delete(f, "RetryCount")
	delete(f, "UpstreamInfo")
	delete(f, "SessionConfig")
	delete(f, "Description")
	delete(f, "EnableHealthCheck")
	delete(f, "HealthCheck")
	delete(f, "PreserveHost")
	delete(f, "LogConfig")
	delete(f, "ParamRewriteConfig")
	delete(f, "ResponseContentType")
	delete(f, "MappingConfig")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerStatusRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp server状态</p><p>枚举值：</p><ul><li>Online： 上线</li><li>Offline： 下线</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

type ModifyCloudNativeAPIGatewayMCPServerStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp server状态</p><p>枚举值：</p><ul><li>Online： 上线</li><li>Offline： 下线</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Status")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPServerStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPServerStatusResponseParams struct {
	// <p>创建结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPServerStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPServerStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPServerStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPServerStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolACLRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP工具ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>鉴权类型</p><p>枚举值：</p><ul><li>None： 继承server鉴权类型</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>需要关联的消费者ID列表</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>需要关联的消费者组ID列表</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

type ModifyCloudNativeAPIGatewayMCPToolACLRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP服务ID</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>MCP工具ID</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>鉴权类型</p><p>枚举值：</p><ul><li>None： 继承server鉴权类型</li><li>Allow： 白名单</li><li>Deny： 黑名单</li></ul>
	ACLType *string `json:"ACLType,omitnil,omitempty" name:"ACLType"`

	// <p>需要关联的消费者ID列表</p>
	ACLConsumerIds []*string `json:"ACLConsumerIds,omitnil,omitempty" name:"ACLConsumerIds"`

	// <p>需要关联的消费者组ID列表</p>
	ACLConsumerGroupIds []*string `json:"ACLConsumerGroupIds,omitnil,omitempty" name:"ACLConsumerGroupIds"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolACLRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolACLRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ACLType")
	delete(f, "ACLConsumerIds")
	delete(f, "ACLConsumerGroupIds")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolACLRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolACLResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolACLResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolACLResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolACLResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolACLResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolGroupRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>MCP Tool分组的命名冲突处理策略</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP Tool分组的描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP Tool分组的展示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP Tool分组内的工具数量上限</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`
}

type ModifyCloudNativeAPIGatewayMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>MCP Tool分组的命名冲突处理策略</p>
	ConflictStrategy *string `json:"ConflictStrategy,omitnil,omitempty" name:"ConflictStrategy"`

	// <p>MCP Tool分组的描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>MCP Tool分组的展示名称</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>MCP Tool分组内的工具数量上限</p>
	ToolCountLimit *uint64 `json:"ToolCountLimit,omitnil,omitempty" name:"ToolCountLimit"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "ConflictStrategy")
	delete(f, "Description")
	delete(f, "DisplayName")
	delete(f, "ToolCountLimit")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolGroupResponseParams struct {
	// <p>修改结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolGroupResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>工具名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>报文格式</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>请求方法</p><p>枚举值：</p><ul><li>GET： GET</li><li>PUT： PUT</li><li>POST： POST</li><li>DELETE： DELETE</li><li>PATCH： PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>展示</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>输入参数</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type ModifyCloudNativeAPIGatewayMCPToolRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>工具名字</p>
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// <p>路径</p>
	Path *string `json:"Path,omitnil,omitempty" name:"Path"`

	// <p>报文格式</p>
	ContentType *string `json:"ContentType,omitnil,omitempty" name:"ContentType"`

	// <p>请求方法</p><p>枚举值：</p><ul><li>GET： GET</li><li>PUT： PUT</li><li>POST： POST</li><li>DELETE： DELETE</li><li>PATCH： PATCH</li></ul>
	Method *string `json:"Method,omitnil,omitempty" name:"Method"`

	// <p>展示</p>
	DisplayName *string `json:"DisplayName,omitnil,omitempty" name:"DisplayName"`

	// <p>输入参数</p>
	InputParams []*CNAPIGwMCPToolParam `json:"InputParams,omitnil,omitempty" name:"InputParams"`

	// <p>描述</p>
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// <p>tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "Name")
	delete(f, "Path")
	delete(f, "ContentType")
	delete(f, "Method")
	delete(f, "DisplayName")
	delete(f, "InputParams")
	delete(f, "Description")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolStatusRequestParams struct {
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp tool 状态</p><p>枚举值：</p><ul><li>Enable： 启用</li><li>Disable： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>mcp tool id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

type ModifyCloudNativeAPIGatewayMCPToolStatusRequest struct {
	*tchttp.BaseRequest
	
	// <p>实例 ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>mcp server id</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>mcp tool 状态</p><p>枚举值：</p><ul><li>Enable： 启用</li><li>Disable： 禁用</li></ul>
	Status *string `json:"Status,omitnil,omitempty" name:"Status"`

	// <p>mcp tool id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolStatusRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "Status")
	delete(f, "ToolId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewayMCPToolStatusRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayMCPToolStatusResponseParams struct {
	// <p>创建结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewayMCPToolStatusResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewayMCPToolStatusResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewayMCPToolStatusResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewayMCPToolStatusResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewayRequestParams struct {
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 是否开启实例删除保护,默认false
	DeleteProtect *bool `json:"DeleteProtect,omitnil,omitempty" name:"DeleteProtect"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否开启 CLS 日志。暂时取值只能是 true，即只能从关闭状态变成开启状态。
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// 公网计费模式。可选取值 BANDWIDTH | TRAFFIC ，表示按带宽和按流量计费。
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
}

type ModifyCloudNativeAPIGatewayRequest struct {
	*tchttp.BaseRequest
	
	// 云原生API网关实例ID。
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 是否开启实例删除保护,默认false
	DeleteProtect *bool `json:"DeleteProtect,omitnil,omitempty" name:"DeleteProtect"`

	// 云原生API网关描述信息, 最多支持120个字符。
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`

	// 是否开启 CLS 日志。暂时取值只能是 true，即只能从关闭状态变成开启状态。
	EnableCls *bool `json:"EnableCls,omitnil,omitempty" name:"EnableCls"`

	// 公网计费模式。可选取值 BANDWIDTH | TRAFFIC ，表示按带宽和按流量计费。
	InternetPayMode *string `json:"InternetPayMode,omitnil,omitempty" name:"InternetPayMode"`

	// 云原生API网关名字, 最多支持60个字符。
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`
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
	delete(f, "DeleteProtect")
	delete(f, "Description")
	delete(f, "EnableCls")
	delete(f, "InternetPayMode")
	delete(f, "Name")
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
type ModifyCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// 实例 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// 描述,200字以内
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

type ModifyCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// 实例 ID
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 密钥名字
	Name *string `json:"Name,omitnil,omitempty" name:"Name"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`

	// 描述,200字以内
	Description *string `json:"Description,omitnil,omitempty" name:"Description"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "Name")
	delete(f, "SecretKeyId")
	delete(f, "Description")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "ModifyCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type ModifyCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type ModifyCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *ModifyCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *ModifyCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *ModifyCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveAIGWAuthResourceFromConsumerRequestParams struct {
	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID列表</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type RemoveAIGWAuthResourceFromConsumerRequest struct {
	*tchttp.BaseRequest
	
	// <p>消费者ID</p>
	ConsumerId *string `json:"ConsumerId,omitnil,omitempty" name:"ConsumerId"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID列表</p>
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *RemoveAIGWAuthResourceFromConsumerRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveAIGWAuthResourceFromConsumerRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerId")
	delete(f, "GatewayId")
	delete(f, "ResourceIds")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveAIGWAuthResourceFromConsumerRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveAIGWAuthResourceFromConsumerResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveAIGWAuthResourceFromConsumerResponse struct {
	*tchttp.BaseResponse
	Response *RemoveAIGWAuthResourceFromConsumerResponseParams `json:"Response"`
}

func (r *RemoveAIGWAuthResourceFromConsumerResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveAIGWAuthResourceFromConsumerResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveAIGWConsumerAuthFromResourceRequestParams struct {
	// <p>消费者ID列表</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type RemoveAIGWConsumerAuthFromResourceRequest struct {
	*tchttp.BaseRequest
	
	// <p>消费者ID列表</p>
	ConsumerIds []*string `json:"ConsumerIds,omitnil,omitempty" name:"ConsumerIds"`

	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>资源ID</p>
	ResourceId *string `json:"ResourceId,omitnil,omitempty" name:"ResourceId"`

	// <p>资源类型</p><p>枚举值：</p><ul><li>ModelAPI： 模型API</li><li>MCPServer： MCP服务</li></ul>
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *RemoveAIGWConsumerAuthFromResourceRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveAIGWConsumerAuthFromResourceRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerIds")
	delete(f, "GatewayId")
	delete(f, "ResourceId")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveAIGWConsumerAuthFromResourceRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveAIGWConsumerAuthFromResourceResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveAIGWConsumerAuthFromResourceResponse struct {
	*tchttp.BaseResponse
	Response *RemoveAIGWConsumerAuthFromResourceResponseParams `json:"Response"`
}

func (r *RemoveAIGWConsumerAuthFromResourceResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveAIGWConsumerAuthFromResourceResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupRequestParams struct {
	// 分组id
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源ID列表
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 资源类型
	// 
	// - ModelAPI: 模型API
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

type RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupRequest struct {
	*tchttp.BaseRequest
	
	// 分组id
	ConsumerGroupId *string `json:"ConsumerGroupId,omitnil,omitempty" name:"ConsumerGroupId"`

	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源ID列表
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 资源类型
	// 
	// - ModelAPI: 模型API
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`
}

func (r *RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "ConsumerGroupId")
	delete(f, "GatewayId")
	delete(f, "ResourceIds")
	delete(f, "ResourceType")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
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
type RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组的ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>待移除的Tools的ID</p>
	ToolIdList []*string `json:"ToolIdList,omitnil,omitempty" name:"ToolIdList"`
}

type RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Tool分组的ID</p>
	GroupId *string `json:"GroupId,omitnil,omitempty" name:"GroupId"`

	// <p>待移除的Tools的ID</p>
	ToolIdList []*string `json:"ToolIdList,omitnil,omitempty" name:"ToolIdList"`
}

func (r *RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "GroupId")
	delete(f, "ToolIdList")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponseParams struct {
	// <p>Tool移除结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse struct {
	*tchttp.BaseResponse
	Response *RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponseParams `json:"Response"`
}

func (r *RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RemoveCloudNativeAPIGatewayToolsFromMCPToolGroupResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackCloudNativeAPIGatewayMCPToolVersionRequestParams struct {
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

type RollbackCloudNativeAPIGatewayMCPToolVersionRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例 id</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCPserverId</p>
	ServerId *string `json:"ServerId,omitnil,omitempty" name:"ServerId"`

	// <p>工具 id</p>
	ToolId *string `json:"ToolId,omitnil,omitempty" name:"ToolId"`

	// <p>mcp tool版本</p>
	ToolVersion *string `json:"ToolVersion,omitnil,omitempty" name:"ToolVersion"`
}

func (r *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackCloudNativeAPIGatewayMCPToolVersionRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ServerId")
	delete(f, "ToolId")
	delete(f, "ToolVersion")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "RollbackCloudNativeAPIGatewayMCPToolVersionRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type RollbackCloudNativeAPIGatewayMCPToolVersionResponseParams struct {
	// <p>操作结果</p>
	Result *bool `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type RollbackCloudNativeAPIGatewayMCPToolVersionResponse struct {
	*tchttp.BaseResponse
	Response *RollbackCloudNativeAPIGatewayMCPToolVersionResponseParams `json:"Response"`
}

func (r *RollbackCloudNativeAPIGatewayMCPToolVersionResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *RollbackCloudNativeAPIGatewayMCPToolVersionResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindCloudNativeAPIGatewaySecretKeyRequestParams struct {
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源类型
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源ID，当前最多支持一个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

type UnbindCloudNativeAPIGatewaySecretKeyRequest struct {
	*tchttp.BaseRequest
	
	// 网关实例id
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// 资源类型
	ResourceType *string `json:"ResourceType,omitnil,omitempty" name:"ResourceType"`

	// 资源ID，当前最多支持一个
	ResourceIds []*string `json:"ResourceIds,omitnil,omitempty" name:"ResourceIds"`

	// 密钥id
	SecretKeyId *string `json:"SecretKeyId,omitnil,omitempty" name:"SecretKeyId"`
}

func (r *UnbindCloudNativeAPIGatewaySecretKeyRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindCloudNativeAPIGatewaySecretKeyRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "ResourceType")
	delete(f, "ResourceIds")
	delete(f, "SecretKeyId")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UnbindCloudNativeAPIGatewaySecretKeyRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UnbindCloudNativeAPIGatewaySecretKeyResponseParams struct {
	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UnbindCloudNativeAPIGatewaySecretKeyResponse struct {
	*tchttp.BaseResponse
	Response *UnbindCloudNativeAPIGatewaySecretKeyResponseParams `json:"Response"`
}

func (r *UnbindCloudNativeAPIGatewaySecretKeyResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UnbindCloudNativeAPIGatewaySecretKeyResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayMCPToolsRequestParams struct {
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>待导入的MCP Tools列表</p>
	Tools []*CNAPIGwMCPTool `json:"Tools,omitnil,omitempty" name:"Tools"`
}

type UpdateCloudNativeAPIGatewayMCPToolsRequest struct {
	*tchttp.BaseRequest
	
	// <p>网关实例ID</p>
	GatewayId *string `json:"GatewayId,omitnil,omitempty" name:"GatewayId"`

	// <p>MCP Server ID</p>
	MCPServerId *string `json:"MCPServerId,omitnil,omitempty" name:"MCPServerId"`

	// <p>待导入的MCP Tools列表</p>
	Tools []*CNAPIGwMCPTool `json:"Tools,omitnil,omitempty" name:"Tools"`
}

func (r *UpdateCloudNativeAPIGatewayMCPToolsRequest) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayMCPToolsRequest) FromJsonString(s string) error {
	f := make(map[string]interface{})
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		return err
	}
	delete(f, "GatewayId")
	delete(f, "MCPServerId")
	delete(f, "Tools")
	if len(f) > 0 {
		return tcerr.NewTencentCloudSDKError("ClientError.BuildRequestError", "UpdateCloudNativeAPIGatewayMCPToolsRequest has unknown keys!", "")
	}
	return json.Unmarshal([]byte(s), &r)
}

// Predefined struct for user
type UpdateCloudNativeAPIGatewayMCPToolsResponseParams struct {
	// <p>导入任务的ID</p>
	Result *string `json:"Result,omitnil,omitempty" name:"Result"`

	// 唯一请求 ID，由服务端生成，每次请求都会返回（若请求因其他原因未能抵达服务端，则该次请求不会获得 RequestId）。定位问题时需要提供该次请求的 RequestId。
	RequestId *string `json:"RequestId,omitnil,omitempty" name:"RequestId"`
}

type UpdateCloudNativeAPIGatewayMCPToolsResponse struct {
	*tchttp.BaseResponse
	Response *UpdateCloudNativeAPIGatewayMCPToolsResponseParams `json:"Response"`
}

func (r *UpdateCloudNativeAPIGatewayMCPToolsResponse) ToJsonString() string {
    b, _ := json.Marshal(r)
    return string(b)
}

// FromJsonString It is highly **NOT** recommended to use this function
// because it has no param check, nor strict type check
func (r *UpdateCloudNativeAPIGatewayMCPToolsResponse) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), &r)
}