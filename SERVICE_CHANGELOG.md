# Release v1.3.244

## 腾讯云智能体开发平台(adp) 版本：2026-05-20

### 第 49 次发布

发布时间：2026-12-24 01:03:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeConversationList](https://cloud.tencent.com/document/api/1759/132518)

	* 新增入参：IgnoreAgentId


修改数据结构：

* [Conversation](https://cloud.tencent.com/document/api/1759/132545#Conversation)

	* 新增成员：LastMessageTime


### 第 48 次发布

发布时间：2026-12-11 01:03:43

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ConsumptionDetail](https://cloud.tencent.com/document/api/1759/132545#ConsumptionDetail)

	* 新增成员：SpaceId, ResourceId


### 第 47 次发布

发布时间：2026-12-09 01:03:27

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCategoryList](https://cloud.tencent.com/document/api/1759/138142)

	* 新增入参：SpaceId

* [DescribeConflictQA](https://cloud.tencent.com/document/api/1759/138141)

	* 新增入参：SpaceId

* [DescribeConflictQASummaryList](https://cloud.tencent.com/document/api/1759/138140)

	* 新增入参：SpaceId

* [DescribeDoc](https://cloud.tencent.com/document/api/1759/138139)

	* 新增入参：SpaceId

* [DescribeDocSummaryList](https://cloud.tencent.com/document/api/1759/138138)

	* 新增入参：SpaceId

* [DescribeLabel](https://cloud.tencent.com/document/api/1759/138135)

	* 新增入参：SpaceId

* [DescribeLabelSummaryList](https://cloud.tencent.com/document/api/1759/138134)

	* 新增入参：SpaceId

* [DescribeQA](https://cloud.tencent.com/document/api/1759/138133)

	* 新增入参：SpaceId

* [DescribeQASummaryList](https://cloud.tencent.com/document/api/1759/138132)

	* 新增入参：SpaceId


修改数据结构：

* [ReleaseRecord](https://cloud.tencent.com/document/api/1759/132545#ReleaseRecord)

	* 新增成员：CompareMode


### 第 46 次发布

发布时间：2026-12-03 01:03:39

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeSystemVariableList](https://cloud.tencent.com/document/api/1759/132528)

	* <font color="#dd0000">**修改入参**：</font>AppId


新增数据结构：

* [FixedValue](https://cloud.tencent.com/document/api/1759/132545#FixedValue)
* [ParamValueConfig](https://cloud.tencent.com/document/api/1759/132545#ParamValueConfig)

修改数据结构：

* [PluginParam](https://cloud.tencent.com/document/api/1759/132545#PluginParam)

	* 新增成员：DefaultValueConfig

* [RequestParam](https://cloud.tencent.com/document/api/1759/132545#RequestParam)

	* 新增成员：DefaultValueConfig

* [SearchAdvancedConfig](https://cloud.tencent.com/document/api/1759/132545#SearchAdvancedConfig)

	* 新增成员：GraphDecomposeModel


### 第 45 次发布

发布时间：2026-12-02 16:19:03

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeResourceUsageList](https://cloud.tencent.com/document/api/1759/141648)

新增数据结构：

* [CommandExecutionInfo](https://cloud.tencent.com/document/api/1759/132545#CommandExecutionInfo)
* [ConversationSecureInput](https://cloud.tencent.com/document/api/1759/132545#ConversationSecureInput)
* [ConversationSecureInputItem](https://cloud.tencent.com/document/api/1759/132545#ConversationSecureInputItem)
* [ResourceUsage](https://cloud.tencent.com/document/api/1759/132545#ResourceUsage)

修改数据结构：

* [ConversationContent](https://cloud.tencent.com/document/api/1759/132545#ConversationContent)

	* 新增成员：SecureInput

* [ConversationMessageExtraInfo](https://cloud.tencent.com/document/api/1759/132545#ConversationMessageExtraInfo)

	* 新增成员：CommandExecutionInfo, ToolDescription

* [SearchContext](https://cloud.tencent.com/document/api/1759/132545#SearchContext)

	* 新增成员：SpaceId


### 第 44 次发布

发布时间：2026-12-01 01:03:38

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AppTriggerGongfengWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerGongfengWebhookConfig)

	* 新增成员：ProjectName

* [AppTriggerTAPDWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerTAPDWebhookConfig)

	* 新增成员：ProjectName


### 第 43 次发布

发布时间：2026-11-26 01:03:47

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ConnectorKnowledgeScope](https://cloud.tencent.com/document/api/1759/132545#ConnectorKnowledgeScope)
* [ConnectorResource](https://cloud.tencent.com/document/api/1759/132545#ConnectorResource)
* [ConnectorResourceRef](https://cloud.tencent.com/document/api/1759/132545#ConnectorResourceRef)

修改数据结构：

* [AgentPluginConfig](https://cloud.tencent.com/document/api/1759/132545#AgentPluginConfig)

	* 新增成员：KnowledgeScope

* [DocParseConfig](https://cloud.tencent.com/document/api/1759/132545#DocParseConfig)

	* 新增成员：ParseStrategy


### 第 42 次发布

发布时间：2026-11-25 01:03:26

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAppTrigger](https://cloud.tencent.com/document/api/1759/135012)

	* 新增入参：AgentId

* [ModifyAppTrigger](https://cloud.tencent.com/document/api/1759/134999)

	* 新增出参：Credential


新增数据结构：

* [AppTriggerGongfengWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerGongfengWebhookConfig)
* [AppTriggerTAPDWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerTAPDWebhookConfig)
* [AppTriggerWebhookConfigExt](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookConfigExt)
* [AppTriggerWebhookCredential](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookCredential)
* [FileSplitModel](https://cloud.tencent.com/document/api/1759/132545#FileSplitModel)
* [HeaderExtractModel](https://cloud.tencent.com/document/api/1759/132545#HeaderExtractModel)

修改数据结构：

* [AppModelConfig](https://cloud.tencent.com/document/api/1759/132545#AppModelConfig)

	* 新增成员：FileSplitModel, HeaderExtractModel

* [AppTrigger](https://cloud.tencent.com/document/api/1759/132545#AppTrigger)

	* 新增成员：AgentId

* [AppTriggerSummary](https://cloud.tencent.com/document/api/1759/132545#AppTriggerSummary)

	* 新增成员：WebhookProvider

* [AppTriggerWebhookConfig](https://cloud.tencent.com/document/api/1759/132545#AppTriggerWebhookConfig)

	* 新增成员：WebhookConfigExt, WebhookProvider

* [Variable](https://cloud.tencent.com/document/api/1759/132545#Variable)

	* 新增成员：ValueScope


### 第 41 次发布

发布时间：2026-11-24 11:04:59

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreatePromptTemplate](https://cloud.tencent.com/document/api/1759/141304)
* [CreatePromptTemplateLabel](https://cloud.tencent.com/document/api/1759/141303)
* [DeletePromptTemplate](https://cloud.tencent.com/document/api/1759/141302)
* [DeletePromptTemplateLabel](https://cloud.tencent.com/document/api/1759/141301)
* [DescribePromptTemplate](https://cloud.tencent.com/document/api/1759/141300)
* [DescribePromptTemplateCategoryList](https://cloud.tencent.com/document/api/1759/141299)
* [DescribePromptTemplateLabelList](https://cloud.tencent.com/document/api/1759/141298)
* [DescribePromptTemplateSummaryList](https://cloud.tencent.com/document/api/1759/141297)
* [FavoritePromptTemplate](https://cloud.tencent.com/document/api/1759/141296)
* [ModifyPromptTemplate](https://cloud.tencent.com/document/api/1759/141295)
* [UnfavoritePromptTemplate](https://cloud.tencent.com/document/api/1759/141294)

新增数据结构：

* [Audit](https://cloud.tencent.com/document/api/1759/132545#Audit)
* [PromptTemplate](https://cloud.tencent.com/document/api/1759/132545#PromptTemplate)
* [PromptTemplateCategory](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateCategory)
* [PromptTemplateCategoryGroup](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateCategoryGroup)
* [PromptTemplateLabel](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateLabel)
* [PromptTemplateProfile](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateProfile)
* [PromptTemplateSpec](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateSpec)
* [PromptTemplateSummary](https://cloud.tencent.com/document/api/1759/132545#PromptTemplateSummary)



## Agent 沙箱服务(ags) 版本：2025-09-20

### 第 51 次发布

发布时间：2026-12-25 01:05:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAsyncTask](https://cloud.tencent.com/document/api/1814/142817)
* [ResizeSandboxInstance](https://cloud.tencent.com/document/api/1814/142818)

新增数据结构：

* [AsyncTask](https://cloud.tencent.com/document/api/1814/124823#AsyncTask)
* [AsyncTaskDetails](https://cloud.tencent.com/document/api/1814/124823#AsyncTaskDetails)
* [AsyncTaskError](https://cloud.tencent.com/document/api/1814/124823#AsyncTaskError)
* [AsyncTaskResizeDetails](https://cloud.tencent.com/document/api/1814/124823#AsyncTaskResizeDetails)
* [ResizeResources](https://cloud.tencent.com/document/api/1814/124823#ResizeResources)

### 第 50 次发布

发布时间：2026-12-24 01:05:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [StartSandboxInstance](https://cloud.tencent.com/document/api/1814/124816)

	* 新增入参：QuotaGroupId


### 第 49 次发布

发布时间：2026-12-23 01:05:04

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePreCacheImageTask](https://cloud.tencent.com/document/api/1814/127508)

	* 新增入参：ImageRegistryConfig


新增数据结构：

* [ImageRegistryConfig](https://cloud.tencent.com/document/api/1814/124823#ImageRegistryConfig)
* [ImageRegistryNetworkConfig](https://cloud.tencent.com/document/api/1814/124823#ImageRegistryNetworkConfig)

### 第 48 次发布

发布时间：2026-12-22 01:04:49

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DeletePreCacheImage](https://cloud.tencent.com/document/api/1814/139442)

	* 新增入参：PreCacheType

* [DescribePreCacheImageList](https://cloud.tencent.com/document/api/1814/139441)

	* 新增入参：PreCacheType


### 第 47 次发布

发布时间：2026-12-16 01:05:09

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [LivenessProbeConfiguration](https://cloud.tencent.com/document/api/1814/124823#LivenessProbeConfiguration)
* [RestartConfiguration](https://cloud.tencent.com/document/api/1814/124823#RestartConfiguration)

修改数据结构：

* [CustomConfiguration](https://cloud.tencent.com/document/api/1814/124823#CustomConfiguration)

	* 新增成员：LivenessProbe, RestartPolicy, RestartConfig

* [CustomConfigurationDetail](https://cloud.tencent.com/document/api/1814/124823#CustomConfigurationDetail)

	* 新增成员：LivenessProbe, RestartPolicy, RestartConfig


### 第 46 次发布

发布时间：2026-12-14 01:05:02

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribePreCacheImageList](https://cloud.tencent.com/document/api/1814/139441)

	* 新增入参：Limit, Offset


修改数据结构：

* [APIKeyInfo](https://cloud.tencent.com/document/api/1814/124823#APIKeyInfo)

	* 新增成员：LastUsedAt


### 第 45 次发布

发布时间：2026-12-11 01:05:12

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateSandboxTool](https://cloud.tencent.com/document/api/1814/124809)

	* 新增入参：LogConfiguration


修改数据结构：

* [PreCacheImage](https://cloud.tencent.com/document/api/1814/124823#PreCacheImage)

	* 新增成员：IdleTTL, ExpireTime, PreCacheImageRepositoryId


### 第 44 次发布

发布时间：2026-12-10 01:04:53

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [StartSandboxInstance](https://cloud.tencent.com/document/api/1814/124816)

	* 新增入参：ComputerConfiguration


新增数据结构：

* [InitScript](https://cloud.tencent.com/document/api/1814/124823#InitScript)
* [Resolution](https://cloud.tencent.com/document/api/1814/124823#Resolution)

修改数据结构：

* [WAAConfiguration](https://cloud.tencent.com/document/api/1814/124823#WAAConfiguration)

	* 新增成员：Resolution, InitScript


### 第 43 次发布

发布时间：2026-12-03 01:05:08

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateVolume](https://cloud.tencent.com/document/api/1814/141666)
* [CreateVolumeTemplate](https://cloud.tencent.com/document/api/1814/141661)
* [DeleteVolume](https://cloud.tencent.com/document/api/1814/141665)
* [DeleteVolumeTemplate](https://cloud.tencent.com/document/api/1814/141660)
* [DescribeVolumeList](https://cloud.tencent.com/document/api/1814/141664)
* [DescribeVolumeTemplateList](https://cloud.tencent.com/document/api/1814/141659)
* [UpdateVolume](https://cloud.tencent.com/document/api/1814/141663)
* [UpdateVolumeTemplate](https://cloud.tencent.com/document/api/1814/141658)

新增数据结构：

* [AgentCbsSource](https://cloud.tencent.com/document/api/1814/124823#AgentCbsSource)
* [AgentCbsSpec](https://cloud.tencent.com/document/api/1814/124823#AgentCbsSpec)
* [CfsSource](https://cloud.tencent.com/document/api/1814/124823#CfsSource)
* [CfsSpec](https://cloud.tencent.com/document/api/1814/124823#CfsSpec)
* [CosSource](https://cloud.tencent.com/document/api/1814/124823#CosSource)
* [CosSpec](https://cloud.tencent.com/document/api/1814/124823#CosSpec)
* [Storage](https://cloud.tencent.com/document/api/1814/124823#Storage)
* [StorageSpec](https://cloud.tencent.com/document/api/1814/124823#StorageSpec)
* [Volume](https://cloud.tencent.com/document/api/1814/124823#Volume)
* [VolumeTemplate](https://cloud.tencent.com/document/api/1814/124823#VolumeTemplate)

### 第 42 次发布

发布时间：2026-11-27 01:07:08

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SandboxInstance](https://cloud.tencent.com/document/api/1814/124823#SandboxInstance)

	* 新增成员：SubAccountUin


### 第 41 次发布

发布时间：2026-11-26 01:05:30

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePreCacheImageTask](https://cloud.tencent.com/document/api/1814/127508)

	* 新增入参：IdleTTL

* [DescribePreCacheImageTask](https://cloud.tencent.com/document/api/1814/127507)

	* 新增出参：IdleTTL, ExpireTime


### 第 40 次发布

发布时间：2026-11-20 19:48:37

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreatePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141176)
* [DeletePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141175)
* [DescribePreCacheImageCleanupPolicyList](https://cloud.tencent.com/document/api/1814/141174)
* [UpdatePreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/141173)

修改接口：

* [StartSandboxInstance](https://cloud.tencent.com/document/api/1814/124816)

	* 新增入参：StorageMounts


新增数据结构：

* [PreCacheImageCleanupPolicy](https://cloud.tencent.com/document/api/1814/124823#PreCacheImageCleanupPolicy)



## 应用型负载均衡(alb) 版本：2025-10-30

### 第 6 次发布

发布时间：2026-12-03 01:06:13

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [CorsConfig](https://cloud.tencent.com/document/api/1822/133738#CorsConfig)

修改数据结构：

* [RuleAction](https://cloud.tencent.com/document/api/1822/133738#RuleAction)

	* 新增成员：CorsConfig




## 音频内容安全(ams) 版本：2020-12-29

### 第 22 次发布

发布时间：2026-12-23 01:06:26

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAudioModerationSyncTask](https://cloud.tencent.com/document/api/1219/56755)

	* 新增入参：BizTag

	* 新增出参：SubTag

* [CreateAudioModerationTask](https://cloud.tencent.com/document/api/1219/53257)

	* 新增入参：BizTag

* [DescribeTaskDetail](https://cloud.tencent.com/document/api/1219/53256)

	* 新增出参：BizTag


修改数据结构：

* [User](https://cloud.tencent.com/document/api/1219/53259#User)


### 第 21 次发布

发布时间：2026-12-11 01:06:40

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AudioResult](https://cloud.tencent.com/document/api/1219/53259#AudioResult)

	* 新增成员：HitSnippetInfos




## 音频内容安全(ams) 版本：2020-06-08



## T-Sec-DDoS防护(Anti-DDoS)(antiddos) 版本：2025-09-03

### 第 2 次发布

发布时间：2026-11-27 01:09:15

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateProtection](https://cloud.tencent.com/document/api/297/141404)
* [DeleteProtection](https://cloud.tencent.com/document/api/297/141403)
* [DescribeDDoSProtectionPolicy](https://cloud.tencent.com/document/api/297/141407)
* [DescribeProtectionResources](https://cloud.tencent.com/document/api/297/141399)
* [DescribeProtections](https://cloud.tencent.com/document/api/297/141402)
* [DescribeResourceProtections](https://cloud.tencent.com/document/api/297/141398)
* [ModifyDDoSProtectionPolicy](https://cloud.tencent.com/document/api/297/141406)
* [ModifyProtection](https://cloud.tencent.com/document/api/297/141401)
* [ModifyProtectionResource](https://cloud.tencent.com/document/api/297/141397)

新增数据结构：

* [AbnormalConnectCondition](https://cloud.tencent.com/document/api/297/131106#AbnormalConnectCondition)
* [AbnormalConnectionLimit](https://cloud.tencent.com/document/api/297/131106#AbnormalConnectionLimit)
* [ConnectionProtectionConfig](https://cloud.tencent.com/document/api/297/131106#ConnectionProtectionConfig)
* [DefaultProtectionConfig](https://cloud.tencent.com/document/api/297/131106#DefaultProtectionConfig)
* [GeoBlockingConfig](https://cloud.tencent.com/document/api/297/131106#GeoBlockingConfig)
* [IPACLRule](https://cloud.tencent.com/document/api/297/131106#IPACLRule)
* [IPACLRules](https://cloud.tencent.com/document/api/297/131106#IPACLRules)
* [PacketFilterCondition](https://cloud.tencent.com/document/api/297/131106#PacketFilterCondition)
* [PacketFilterRule](https://cloud.tencent.com/document/api/297/131106#PacketFilterRule)
* [PacketFilterRules](https://cloud.tencent.com/document/api/297/131106#PacketFilterRules)
* [PacketMatchContent](https://cloud.tencent.com/document/api/297/131106#PacketMatchContent)
* [PortACLRule](https://cloud.tencent.com/document/api/297/131106#PortACLRule)
* [PortACLRules](https://cloud.tencent.com/document/api/297/131106#PortACLRules)
* [PortRange](https://cloud.tencent.com/document/api/297/131106#PortRange)
* [ProtectionFilter](https://cloud.tencent.com/document/api/297/131106#ProtectionFilter)
* [ProtectionInfo](https://cloud.tencent.com/document/api/297/131106#ProtectionInfo)
* [ProtectionPolicy](https://cloud.tencent.com/document/api/297/131106#ProtectionPolicy)
* [ProtocolBlockingConfig](https://cloud.tencent.com/document/api/297/131106#ProtocolBlockingConfig)
* [ResourceInfo](https://cloud.tencent.com/document/api/297/131106#ResourceInfo)
* [ResourceProtection](https://cloud.tencent.com/document/api/297/131106#ResourceProtection)
* [SizeRange](https://cloud.tencent.com/document/api/297/131106#SizeRange)
* [SpeedLimitRule](https://cloud.tencent.com/document/api/297/131106#SpeedLimitRule)
* [SpeedLimitRules](https://cloud.tencent.com/document/api/297/131106#SpeedLimitRules)
* [TagInfo](https://cloud.tencent.com/document/api/297/131106#TagInfo)
* [TrafficSignatureConfig](https://cloud.tencent.com/document/api/297/131106#TrafficSignatureConfig)



## T-Sec-DDoS防护(Anti-DDoS)(antiddos) 版本：2020-03-09



## AI Agent 安全网关(apis) 版本：2024-08-01

### 第 18 次发布

发布时间：2026-12-10 01:08:27

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AgentAppModelServiceDTO](https://cloud.tencent.com/document/api/1627/129635#AgentAppModelServiceDTO)

	* 新增成员：AllowedModels, AgentCredentialID


### 第 17 次发布

发布时间：2026-11-26 01:09:20

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgentCredential](https://cloud.tencent.com/document/api/1627/129675)

	* 新增入参：InstanceID, Name, Type, Content

	* 新增出参：Data

* [DeleteAgentCredential](https://cloud.tencent.com/document/api/1627/129674)

	* 新增入参：InstanceID, ID

	* 新增出参：Data

* [DescribeAgentCredential](https://cloud.tencent.com/document/api/1627/129673)

	* 新增入参：InstanceID, ID

	* 新增出参：Data

* [DescribeAgentCredentials](https://cloud.tencent.com/document/api/1627/129672)

	* 新增入参：Limit, InstanceID, NotIDs, Status, Offset, Keyword, IDs, Type, Sort

	* 新增出参：Data

* [ModifyAgentCredential](https://cloud.tencent.com/document/api/1627/129671)

	* 新增入参：InstanceID, ID, Name, Type, Content

	* 新增出参：Data


新增数据结构：

* [DescribeAgentCredentialsResp](https://cloud.tencent.com/document/api/1627/129635#DescribeAgentCredentialsResp)
* [DescribeAgentCredentialsSortDTO](https://cloud.tencent.com/document/api/1627/129635#DescribeAgentCredentialsSortDTO)

修改数据结构：

* [McpSecurityRulesVO](https://cloud.tencent.com/document/api/1627/129635#McpSecurityRulesVO)

	* <font color="#dd0000">**修改成员**：</font>ID, Type, Name, Description, RiskLevel, VersionNumber, Status, Act, SupportActs, BodyType, IconType

* [PromptModerateConfigDTO](https://cloud.tencent.com/document/api/1627/129635#PromptModerateConfigDTO)

	* 新增成员：CheckTargets

* [ServiceVO](https://cloud.tencent.com/document/api/1627/129635#ServiceVO)

	* 新增成员：ServiceSecurityRules, ServiceSecurityRulesVO

* [TmsConfigDTO](https://cloud.tencent.com/document/api/1627/129635#TmsConfigDTO)

	* 新增成员：CheckTargets




## 应用性能监控(apm) 版本：2021-06-22

### 第 76 次发布

发布时间：2026-12-11 01:08:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyApmAssociation](https://cloud.tencent.com/document/api/1463/125076)

	* 新增入参：PeerRegion


### 第 75 次发布

发布时间：2026-11-24 01:07:54

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125082)

	* 新增入参：AssociationId

* [DescribeApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125078)

	* 新增入参：AssociationId

* [ModifyApmPrometheusRule](https://cloud.tencent.com/document/api/1463/125075)

	* 新增入参：AssociationId


修改数据结构：

* [ApmPrometheusRules](https://cloud.tencent.com/document/api/1463/64927#ApmPrometheusRules)

	* 新增成员：AssociationId




## 语音识别(asr) 版本：2019-06-14

### 第 53 次发布

发布时间：2026-12-15 01:10:17

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TaskStatus](https://cloud.tencent.com/document/api/1093/37824#TaskStatus)

	* 新增成员：LangType, EngineModelType




## 批量计算(batch) 版本：2017-03-12

### 第 65 次发布

发布时间：2026-12-30 01:09:45

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Placement](https://cloud.tencent.com/document/api/599/15912#Placement)

	* 新增成员：PhysicalMachineIds




## 灾备中心(bdrc) 版本：2026-03-30

### 第 11 次发布

发布时间：2026-12-31 01:09:49

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateFileBackupSource](https://cloud.tencent.com/document/api/1824/143135)
* [DeleteFileBackupSources](https://cloud.tencent.com/document/api/1824/143134)
* [DescribeFileBackupSources](https://cloud.tencent.com/document/api/1824/143133)
* [DescribeFileBackupSourcesDeniedActions](https://cloud.tencent.com/document/api/1824/143132)
* [ModifyFileBackupSource](https://cloud.tencent.com/document/api/1824/143131)

新增数据结构：

* [BackupSourceDeniedAction](https://cloud.tencent.com/document/api/1824/136824#BackupSourceDeniedAction)
* [FileBackupSource](https://cloud.tencent.com/document/api/1824/136824#FileBackupSource)
* [FileStorageConfig](https://cloud.tencent.com/document/api/1824/136824#FileStorageConfig)
* [MediaConfig](https://cloud.tencent.com/document/api/1824/136824#MediaConfig)

### 第 10 次发布

发布时间：2026-12-29 01:09:56

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyCopyPairAttribute](https://cloud.tencent.com/document/api/1824/136754)

	* 新增入参：HostName

* [RunInstancesWithBackupGroup](https://cloud.tencent.com/document/api/1824/136785)

	* 新增入参：InternetAccessible


### 第 9 次发布

发布时间：2026-12-25 01:11:09

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [DiskKmsInfo](https://cloud.tencent.com/document/api/1824/136824#DiskKmsInfo)

修改数据结构：

* [CreateInstanceModel](https://cloud.tencent.com/document/api/1824/136824#CreateInstanceModel)

	* 新增成员：DiskKmsInfos, SecurityGroupIds

* [InternetAccessible](https://cloud.tencent.com/document/api/1824/136824#InternetAccessible)

	* 新增成员：BandwidthPackageId


### 第 8 次发布

发布时间：2026-12-07 01:11:30

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [BackupPlan](https://cloud.tencent.com/document/api/1824/136824#BackupPlan)

	* 新增成员：LatestBackupState

* [PlanInfo](https://cloud.tencent.com/document/api/1824/136824#PlanInfo)

	* 新增成员：LatestBackupState




## 运维安全中心（堡垒机）(bh) 版本：2023-04-18

### 第 44 次发布

发布时间：2026-12-25 01:11:46

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [LoginSetting](https://cloud.tencent.com/document/api/1025/74416#LoginSetting)

	* 新增成员：Timeout


### 第 43 次发布

发布时间：2026-12-09 01:10:53

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeChangePwdTask](https://cloud.tencent.com/document/api/1025/106577)

	* 新增入参：ClientPublicKey


### 第 42 次发布

发布时间：2026-11-25 01:10:41

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ApproveTicket](https://cloud.tencent.com/document/api/1025/141317)
* [DescribeTickets](https://cloud.tencent.com/document/api/1025/141316)

新增数据结构：

* [Ticket](https://cloud.tencent.com/document/api/1025/74416#Ticket)

### 第 41 次发布

发布时间：2026-11-24 01:10:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CheckLDAPConnection](https://cloud.tencent.com/document/api/1025/120145)

	* 新增入参：ResourceId

* [DescribeLDAPUnitSet](https://cloud.tencent.com/document/api/1025/120144)

	* 新增入参：ResourceId

* [ModifyLDAPSetting](https://cloud.tencent.com/document/api/1025/120143)

	* 新增入参：ResourceId


修改数据结构：

* [LoginSetting](https://cloud.tencent.com/document/api/1025/74416#LoginSetting)

	* 新增成员：EnableDeviceFingerprintVerify




## 访问管理(cam) 版本：2019-01-16

### 第 75 次发布

发布时间：2026-12-30 01:13:07

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeUserSAMLConfig](https://cloud.tencent.com/document/api/598/62663)

	* 新增出参：Certificates

* [GetSAMLProvider](https://cloud.tencent.com/document/api/598/34565)

	* 新增出参：Certificates


新增数据结构：

* [IdPMetadataCertificate](https://cloud.tencent.com/document/api/598/33167#IdPMetadataCertificate)

修改数据结构：

* [GroupMemberInfo](https://cloud.tencent.com/document/api/598/33167#GroupMemberInfo)

	* 新增成员：JoinTime


### 第 74 次发布

发布时间：2026-12-16 01:15:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateMessageReceiver](https://cloud.tencent.com/document/api/598/96136)

	* <font color="#dd0000">**修改入参**：</font>CountryCode, PhoneNumber




## 验证码(captcha) 版本：2019-07-22

### 第 21 次发布

发布时间：2026-12-10 01:14:44

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCaptchaResult](https://cloud.tencent.com/document/api/1110/36926)

	* <font color="#dd0000">**删除出参**：</font>Score




## 应用云渲染(car) 版本：2022-01-10

### 第 12 次发布

发布时间：2026-11-24 01:13:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateMCPToken](https://cloud.tencent.com/document/api/1547/141104)

	* 新增入参：ExpireSeconds, TokenName, UserId

	* 新增出参：TokenId, Token

* [DescribeMCPTokens](https://cloud.tencent.com/document/api/1547/141103)

	* 新增入参：Offset, Limit, Filters

	* 新增出参：Tokens, TotalCount

* [RenewMCPToken](https://cloud.tencent.com/document/api/1547/141102)

	* 新增入参：TokenId, ExpireSeconds


新增数据结构：

* [Filter](https://cloud.tencent.com/document/api/1547/141275#Filter)
* [MCPTokenInfo](https://cloud.tencent.com/document/api/1547/141275#MCPTokenInfo)



## 云硬盘(cbs) 版本：2017-03-12

### 第 84 次发布

发布时间：2027-01-01 01:14:05

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DeleteDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143070)

	* 新增入参：ConfigurationTypes

* [DescribeDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143069)

	* 新增入参：ConfigurationTypes

	* 新增出参：DefaultEncryption

* [ModifyDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143068)

	* 新增入参：DefaultEncryption

	* 新增出参：DefaultEncryption


新增数据结构：

* [DefaultEncryption](https://cloud.tencent.com/document/api/362/15669#DefaultEncryption)
* [DefaultEncryptionInput](https://cloud.tencent.com/document/api/362/15669#DefaultEncryptionInput)

### 第 83 次发布

发布时间：2026-12-30 01:14:09

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143070)
* [DescribeDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143069)
* [ModifyDiskSecurityConfigurations](https://cloud.tencent.com/document/api/362/143068)

### 第 82 次发布

发布时间：2026-12-24 01:13:53

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateRemoteDisks](https://cloud.tencent.com/document/api/362/132687)

	* 新增出参：RemoteDiskIdSet

* [DescribeRemoteDisks](https://cloud.tencent.com/document/api/362/132685)

	* 新增入参：RemoteDiskIds




## 云联络中心(ccc) 版本：2020-02-10

### 第 137 次发布

发布时间：2026-11-30 01:27:31

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAutoCalloutTask](https://cloud.tencent.com/document/api/679/69194)

	* 新增入参：HolidaySetting


新增数据结构：

* [DateRange](https://cloud.tencent.com/document/api/679/47715#DateRange)
* [HolidaySetting](https://cloud.tencent.com/document/api/679/47715#HolidaySetting)



## 云数据库 MySQL(cdb) 版本：2017-03-20

### 第 241 次发布

发布时间：2026-12-30 01:15:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [LockAccount](https://cloud.tencent.com/document/api/236/142361)

	* 新增入参：InstanceId, Accounts

* [UnlockAccount](https://cloud.tencent.com/document/api/236/142360)

	* 新增入参：InstanceId, Accounts


### 第 240 次发布

发布时间：2026-12-16 01:18:21

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [LockAccount](https://cloud.tencent.com/document/api/236/142361)
* [UnlockAccount](https://cloud.tencent.com/document/api/236/142360)

修改数据结构：

* [AccountInfo](https://cloud.tencent.com/document/api/236/15878#AccountInfo)

	* 新增成员：AccountLockStatus


### 第 239 次发布

发布时间：2026-12-02 01:15:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCloneInstance](https://cloud.tencent.com/document/api/236/50424)

	* 新增入参：SemiSyncAutoDegrade

* [CreateDBInstance](https://cloud.tencent.com/document/api/236/15871)

	* 新增入参：SemiSyncAutoDegrade

* [CreateDBInstanceHour](https://cloud.tencent.com/document/api/236/15865)

	* 新增入参：SemiSyncAutoDegrade

* [DescribeDBFeatures](https://cloud.tencent.com/document/api/236/85925)

	* 新增出参：SemiSyncAuto

* [ModifyDBInstanceModes](https://cloud.tencent.com/document/api/236/123856)

	* 新增入参：SemiSyncAutoDegrade

* [UpgradeDBInstance](https://cloud.tencent.com/document/api/236/15876)

	* 新增入参：SemiSyncAutoDegrade


### 第 238 次发布

发布时间：2026-11-27 01:17:43

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCageList](https://cloud.tencent.com/document/api/236/141408)

新增数据结构：

* [CageInfoItem](https://cloud.tencent.com/document/api/236/15878#CageInfoItem)

修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/236/15878#InstanceInfo)

	* 新增成员：CageId




## T-Sec-数据安全审计（DSA）(cds) 版本：2018-04-20

### 第 7 次发布

发布时间：2026-12-23 01:17:19

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AssetsInfo](https://cloud.tencent.com/document/api/856/33913#AssetsInfo)

	* 新增成员：CdbOnMsg




## 腾讯云数据仓库TCHouse-C(cdwch) 版本：2020-09-15

### 第 46 次发布

发布时间：2026-12-29 01:17:28

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [InstanceNode](https://cloud.tencent.com/document/api/1299/83429#InstanceNode)

	* 新增成员：DirectIP




## 腾讯云数据仓库 TCHouse-D(cdwdoris) 版本：2021-12-28

### 第 70 次发布

发布时间：2026-12-30 01:17:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [RestartClusterForConfigs](https://cloud.tencent.com/document/api/1387/109538)

	* 新增入参：GracefulWaitingTime

* [RestartClusterForNode](https://cloud.tencent.com/document/api/1387/102608)

	* 新增入参：GracefulWaitingTime


新增数据结构：

* [KernelUpgradeInfo](https://cloud.tencent.com/document/api/1387/102385#KernelUpgradeInfo)

修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/1387/102385#InstanceInfo)

	* 新增成员：SslFingerprint, SslExpireTime, SslCertSource, KernelUpgradeInfo, RangerDorisEnabled


### 第 69 次发布

发布时间：2026-11-23 01:19:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstanceNew](https://cloud.tencent.com/document/api/1387/102611)

	* 新增入参：CacheDiskType

* [DeleteWorkloadGroup](https://cloud.tencent.com/document/api/1387/109439)

	* 新增入参：ComputeGroup

* [DescribeWorkloadGroup](https://cloud.tencent.com/document/api/1387/109437)

	* 新增出参：NeedPodRebuild

* [ModifyWorkloadGroupStatus](https://cloud.tencent.com/document/api/1387/109430)

	* 新增入参：RestartType


修改数据结构：

* [WorkloadGroupConfig](https://cloud.tencent.com/document/api/1387/102385#WorkloadGroupConfig)

	* 新增成员：ComputeGroup




## 腾讯云数据仓库TCHouse-P(cdwpg) 版本：2020-12-30

### 第 19 次发布

发布时间：2026-12-30 01:18:28

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/878/98895#InstanceInfo)

	* 新增成员：Id

* [InstanceSimpleInfoNew](https://cloud.tencent.com/document/api/878/98895#InstanceSimpleInfoNew)

	* 新增成员：Id

* [SimpleInstanceInfo](https://cloud.tencent.com/document/api/878/98895#SimpleInstanceInfo)

	* 新增成员：Id, UserVPCId, UserSubnetId


### 第 18 次发布

发布时间：2026-11-25 01:19:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeInstanceState](https://cloud.tencent.com/document/api/878/100160)

	* 新增出参：RecoveryState


修改数据结构：

* [InstanceStateItem](https://cloud.tencent.com/document/api/878/98895#InstanceStateItem)

	* 新增成员：RecoveryState




## 专属可用区(cdz) 版本：2022-11-23

### 第 4 次发布

发布时间：2026-11-25 01:19:33

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeUserAvailableCloudDedicatedZones](https://cloud.tencent.com/document/api/1629/141318)

新增数据结构：

* [CloudDedicatedZone](https://cloud.tencent.com/document/api/1629/108683#CloudDedicatedZone)



## 云原生etcd(cetcd) 版本：2022-03-25

### 第 4 次发布

发布时间：2026-12-25 01:20:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteEtcdSnapshot](https://cloud.tencent.com/document/api/1577/142820)
* [DeleteEtcdSnapshotPolicy](https://cloud.tencent.com/document/api/1577/142819)

### 第 3 次发布

发布时间：2026-12-23 01:18:30

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteEtcdInstance](https://cloud.tencent.com/document/api/1577/142614)

### 第 2 次发布

发布时间：2026-12-11 01:19:16

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateEtcdInstance](https://cloud.tencent.com/document/api/1577/128924)

	* 新增入参：Cpu, Mem, StorageType, SecurityGroupIds, Tags


新增数据结构：

* [Tag](https://cloud.tencent.com/document/api/1577/128925#Tag)



## 文件存储(cfs) 版本：2019-07-19

### 第 65 次发布

发布时间：2026-12-28 01:19:53

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ScaleUpFileSystem](https://cloud.tencent.com/document/api/582/90456)

	* 新增入参：TargetCacheSize

	* 新增出参：TargetCacheSize


### 第 64 次发布

发布时间：2026-12-22 01:19:16

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCfsFileSystem](https://cloud.tencent.com/document/api/582/38174)

	* 新增入参：CacheSize


### 第 63 次发布

发布时间：2026-12-18 01:18:48

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCfsRule](https://cloud.tencent.com/document/api/582/38160)

	* 新增入参：RuleDescription

	* 新增出参：RuleDescription

* [UpdateCfsRule](https://cloud.tencent.com/document/api/582/38154)

	* 新增入参：RuleDescription

	* 新增出参：RuleDescription


修改数据结构：

* [InputPermissionGroupRules](https://cloud.tencent.com/document/api/582/38175#InputPermissionGroupRules)

	* 新增成员：RuleDescription

* [PGroupRuleInfo](https://cloud.tencent.com/document/api/582/38175#PGroupRuleInfo)

	* 新增成员：RuleDescription


### 第 62 次发布

发布时间：2026-12-01 01:21:57

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BindAccessCert](https://cloud.tencent.com/document/api/582/141591)
* [DeleteAccessCert](https://cloud.tencent.com/document/api/582/141590)
* [DescribeAccessCerts](https://cloud.tencent.com/document/api/582/141589)
* [DownloadAccessCert](https://cloud.tencent.com/document/api/582/141588)
* [UnbindAccessCert](https://cloud.tencent.com/document/api/582/141587)
* [UpdateAccessCert](https://cloud.tencent.com/document/api/582/141586)

修改接口：

* [CreateCfsFileSystem](https://cloud.tencent.com/document/api/582/38174)

	* 新增入参：KmsKeyId


新增数据结构：

* [CFSCertBindFileSystems](https://cloud.tencent.com/document/api/582/38175#CFSCertBindFileSystems)
* [CFSCerts](https://cloud.tencent.com/document/api/582/38175#CFSCerts)



## 云防火墙(cfw) 版本：2019-09-04

### 第 124 次发布

发布时间：2026-12-21 01:18:58

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeBlockIgnoreList](https://cloud.tencent.com/document/api/1132/86691)

	* <font color="#dd0000">**修改入参**：</font>ShowType


### 第 123 次发布

发布时间：2026-12-04 01:19:51

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [EdgeIpInfo](https://cloud.tencent.com/document/api/1132/49071#EdgeIpInfo)

	* 新增成员：EipChecked


### 第 122 次发布

发布时间：2026-11-27 01:22:51

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyEnterpriseSecurityDispatchStatus](https://cloud.tencent.com/document/api/1132/86969)

	* 新增入参：BindFallbackOnce




## 云托付物理服务器(chc) 版本：2023-04-18

### 第 13 次发布

发布时间：2026-12-11 01:21:35

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ContactCollectInfo](https://cloud.tencent.com/document/api/1448/117193#ContactCollectInfo)

	* 新增成员：Id, CreateTime

* [Personnel](https://cloud.tencent.com/document/api/1448/117193#Personnel)

	* 新增成员：Id, CreateTime

* [PersonnelVisitCar](https://cloud.tencent.com/document/api/1448/117193#PersonnelVisitCar)

	* 新增成员：Id, CreateTime




## 消息队列 CKafka 版(ckafka) 版本：2019-08-19

### 第 156 次发布

发布时间：2026-12-28 01:22:31

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeConnectResources](https://cloud.tencent.com/document/api/597/77797)

	* 新增入参：SelfBuilt


### 第 155 次发布

发布时间：2026-12-23 01:21:40

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateSystemMaintenanceTime](https://cloud.tencent.com/document/api/597/142615)



## 负载均衡(clb) 版本：2018-03-17

### 第 184 次发布

发布时间：2026-12-17 01:28:04

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateIntentRouter](https://cloud.tencent.com/document/api/214/133638)

	* 新增入参：DecisionThreshold

* [ModifyIntentRouterAttribute](https://cloud.tencent.com/document/api/214/133633)

	* 新增入参：DecisionThreshold


修改数据结构：

* [IntentRouterItem](https://cloud.tencent.com/document/api/214/30694#IntentRouterItem)

	* 新增成员：DecisionThreshold

* [IntentRouterTierItem](https://cloud.tencent.com/document/api/214/30694#IntentRouterTierItem)

	* 新增成员：TierDescription

* [TierItem](https://cloud.tencent.com/document/api/214/30694#TierItem)

	* 新增成员：TierDescription


### 第 183 次发布

发布时间：2026-12-11 01:23:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddModelRewrite](https://cloud.tencent.com/document/api/214/133639)

	* 新增入参：Capability

* [DescribeModelRewrite](https://cloud.tencent.com/document/api/214/133634)

	* 新增入参：Capability

* [RemoveModelRewrite](https://cloud.tencent.com/document/api/214/133632)

	* 新增入参：Capability


修改数据结构：

* [RewriteItem](https://cloud.tencent.com/document/api/214/30694#RewriteItem)

	* 新增成员：Capability


### 第 182 次发布

发布时间：2026-12-10 01:24:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateModelRouter](https://cloud.tencent.com/document/api/214/133217)

	* 新增入参：InferenceTimeoutSeconds

* [ModifyModelRouterAttributes](https://cloud.tencent.com/document/api/214/133203)

	* 新增入参：InferenceTimeoutSeconds


### 第 181 次发布

发布时间：2026-12-09 01:23:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateUserGroup](https://cloud.tencent.com/document/api/214/133200)

	* 新增入参：RotationConfig, QoSPriority

* [ModifyUserGroupAttributes](https://cloud.tencent.com/document/api/214/133196)

	* 新增入参：RotationConfig, QoSPriority


新增数据结构：

* [RotationConfig](https://cloud.tencent.com/document/api/214/30694#RotationConfig)

修改数据结构：

* [UserGroupInfo](https://cloud.tencent.com/document/api/214/30694#UserGroupInfo)

	* 新增成员：RotationConfig, QoSPriority


### 第 180 次发布

发布时间：2026-12-08 01:38:17

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [RegenerateKeys](https://cloud.tencent.com/document/api/214/133202)

	* 新增入参：OldKeyRetentionPeriod

	* 新增出参：SkippedKeyIds


新增数据结构：

* [Credential](https://cloud.tencent.com/document/api/214/30694#Credential)

修改数据结构：

* [KeyInfo](https://cloud.tencent.com/document/api/214/30694#KeyInfo)

	* 新增成员：Credentials, IsExternal, LastRotationTime, LastRotationResult, NextRotationTime

* [RegeneratedKey](https://cloud.tencent.com/document/api/214/30694#RegeneratedKey)

	* 新增成员：OldKeyExpireTime


### 第 179 次发布

发布时间：2026-12-07 01:27:10

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyModelRouterAttributes](https://cloud.tencent.com/document/api/214/133203)

	* 新增入参：RealtimeConfig, QoSConfig


新增数据结构：

* [ModelWatermarks](https://cloud.tencent.com/document/api/214/30694#ModelWatermarks)
* [QoSConfig](https://cloud.tencent.com/document/api/214/30694#QoSConfig)
* [Watermarks](https://cloud.tencent.com/document/api/214/30694#Watermarks)

### 第 178 次发布

发布时间：2026-12-03 01:23:39

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateModel](https://cloud.tencent.com/document/api/214/133679)

	* 新增入参：ConnectionType, IntranetSite


### 第 177 次发布

发布时间：2026-12-01 01:26:13

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeUpperModels](https://cloud.tencent.com/document/api/214/133672)

	* 新增入参：ConnectionType, IntranetSite

* [TestModelInputModalities](https://cloud.tencent.com/document/api/214/133666)

	* 新增入参：ConnectionType, IntranetSite

* [TestServiceProviderConnection](https://cloud.tencent.com/document/api/214/133665)

	* 新增入参：ConnectionType, IntranetSite


修改数据结构：

* [ModelKeyInfoItem](https://cloud.tencent.com/document/api/214/30694#ModelKeyInfoItem)

	* 新增成员：ConnectionType, IntranetSite


### 第 176 次发布

发布时间：2026-11-30 01:46:43

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ChatCompletions](https://cloud.tencent.com/document/api/214/133663)

	* 新增出参：ChatResponseAudio


### 第 175 次发布

发布时间：2026-11-27 01:26:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateModelRouter](https://cloud.tencent.com/document/api/214/133217)

	* 新增入参：RealtimeConfig


新增数据结构：

* [RealtimeConfig](https://cloud.tencent.com/document/api/214/30694#RealtimeConfig)
* [RealtimeRoutingStrategyArgs](https://cloud.tencent.com/document/api/214/30694#RealtimeRoutingStrategyArgs)

修改数据结构：

* [Coefficient](https://cloud.tencent.com/document/api/214/30694#Coefficient)

	* 新增成员：InputAudioTokenCoefficient, InputCachedAudioTokenCoefficient, InputImageTokenCoefficient, InputCachedImageTokenCoefficient, OutputAudioTokenCoefficient




## 云应用(cloudapp) 版本：2022-05-30

### 第 12 次发布

发布时间：2026-12-10 01:26:21

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCloudappLicense](https://cloud.tencent.com/document/api/1689/142114)

新增数据结构：

* [DosageInfo](https://cloud.tencent.com/document/api/1689/108875#DosageInfo)
* [ResourcePackLicense](https://cloud.tencent.com/document/api/1689/108875#ResourcePackLicense)

### 第 11 次发布

发布时间：2026-12-09 01:24:43

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [SendMeasures](https://cloud.tencent.com/document/api/1689/142025)

新增数据结构：

* [DosageAttribute](https://cloud.tencent.com/document/api/1689/108875#DosageAttribute)
* [DosageData](https://cloud.tencent.com/document/api/1689/108875#DosageData)

### 第 10 次发布

发布时间：2026-12-04 01:24:10

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [LicenseData](https://cloud.tencent.com/document/api/1689/108875#LicenseData)

	* 新增成员：DosageType

* [SaleParam](https://cloud.tencent.com/document/api/1689/108875#SaleParam)

	* 新增成员：ParamUnit




## 日志服务(cls) 版本：2020-10-16

### 第 192 次发布

发布时间：2026-12-28 01:25:15

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [SampleRuleInfo](https://cloud.tencent.com/document/api/614/56471#SampleRuleInfo)

修改数据结构：

* [ContainerStdoutInfo](https://cloud.tencent.com/document/api/614/56471#ContainerStdoutInfo)

	* 新增成员：ContainerSource

* [ExtractRuleInfo](https://cloud.tencent.com/document/api/614/56471#ExtractRuleInfo)

	* 新增成员：SampleRate, SampleRules


### 第 191 次发布

发布时间：2026-12-16 01:30:08

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TopicInfo](https://cloud.tencent.com/document/api/614/56471#TopicInfo)

	* 新增成员：EnableClsAuditLog


### 第 190 次发布

发布时间：2026-12-15 01:26:05

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCLSDeliverTask](https://cloud.tencent.com/document/api/614/138200)

	* 新增入参：AppendFieldConfig

* [ModifyCLSDeliverTask](https://cloud.tencent.com/document/api/614/138197)

	* 新增入参：AppendFieldConfig


新增数据结构：

* [AppendFieldConfigInfo](https://cloud.tencent.com/document/api/614/56471#AppendFieldConfigInfo)
* [CustomField](https://cloud.tencent.com/document/api/614/56471#CustomField)

修改数据结构：

* [CLSDeliverTaskInfo](https://cloud.tencent.com/document/api/614/56471#CLSDeliverTaskInfo)

	* 新增成员：AppendFieldConfig

* [DeliverRule](https://cloud.tencent.com/document/api/614/56471#DeliverRule)

	* 新增成员：StartTime, EndTime


### 第 189 次发布

发布时间：2026-12-08 01:42:54

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateApiKey](https://cloud.tencent.com/document/api/614/141907)
* [DeleteApiKey](https://cloud.tencent.com/document/api/614/141906)
* [DescribeApiKey](https://cloud.tencent.com/document/api/614/141905)
* [DescribeApiKeys](https://cloud.tencent.com/document/api/614/141904)
* [ModifyApiKeyStatus](https://cloud.tencent.com/document/api/614/141903)

新增数据结构：

* [ApiKeyListItem](https://cloud.tencent.com/document/api/614/56471#ApiKeyListItem)



## 模型路由(cmr) 版本：2018-03-17

### 第 1 次发布

发布时间：2026-12-29 15:44:55

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeKeys](https://cloud.tencent.com/document/api/1829/143035)

新增数据结构：

* [CreditUsage](https://cloud.tencent.com/document/api/1829/143036#CreditUsage)
* [Filter](https://cloud.tencent.com/document/api/1829/143036#Filter)
* [KeyInfo](https://cloud.tencent.com/document/api/1829/143036#KeyInfo)
* [RateLimitConfigForKey](https://cloud.tencent.com/document/api/1829/143036#RateLimitConfigForKey)
* [TagInfo](https://cloud.tencent.com/document/api/1829/143036#TagInfo)



## 云原生智能网关(cngw) 版本：2023-04-18

### 第 22 次发布

发布时间：2026-12-30 01:26:47

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [HostCertStatus](https://cloud.tencent.com/document/api/1826/133161#HostCertStatus)

修改数据结构：

* [KongRoutePreview](https://cloud.tencent.com/document/api/1826/133161#KongRoutePreview)

	* 新增成员：HostCerts, BreakerBadge

* [KongServicePreview](https://cloud.tencent.com/document/api/1826/133161#KongServicePreview)

	* 新增成员：BreakerBadge, FallbackTargetBadge

* [KongUpstreamInfo](https://cloud.tencent.com/document/api/1826/133161#KongUpstreamInfo)

	* 新增成员：HashOn, HashOnHeader, HashOnCookie, HashOnCookiePath, Slots


### 第 21 次发布

发布时间：2026-12-25 01:28:34

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddAIGWAuthResourceToConsumer](https://cloud.tencent.com/document/api/1826/142837)
* [AddAIGWConsumerAuthToResource](https://cloud.tencent.com/document/api/1826/142836)
* [AddCloudNativeAPIGatewayAuthResourceToConsumerGroup](https://cloud.tencent.com/document/api/1826/142835)
* [AddCloudNativeAPIGatewayToolsToMCPToolGroup](https://cloud.tencent.com/document/api/1826/142848)
* [CreateCloudNativeAPIGateway](https://cloud.tencent.com/document/api/1826/142829)
* [CreateCloudNativeAPIGatewayCertificate](https://cloud.tencent.com/document/api/1826/142828)
* [CreateCloudNativeAPIGatewayLLMModelAPIBindModelService](https://cloud.tencent.com/document/api/1826/142839)
* [CreateCloudNativeAPIGatewayMCPToolGroup](https://cloud.tencent.com/document/api/1826/142847)
* [DeleteCloudNativeAPIGateway](https://cloud.tencent.com/document/api/1826/142827)
* [DeleteCloudNativeAPIGatewayCertificate](https://cloud.tencent.com/document/api/1826/142826)
* [DeleteCloudNativeAPIGatewayLLMModelAPIBindModelService](https://cloud.tencent.com/document/api/1826/142838)
* [DeleteCloudNativeAPIGatewayMCPToolGroup](https://cloud.tencent.com/document/api/1826/142846)
* [DescribeCloudNativeAPIGateway](https://cloud.tencent.com/document/api/1826/142825)
* [DescribeCloudNativeAPIGatewayCertificateDetails](https://cloud.tencent.com/document/api/1826/142824)
* [DescribeCloudNativeAPIGatewayCertificates](https://cloud.tencent.com/document/api/1826/142823)
* [DescribeCloudNativeAPIGatewayConsumerGroupList](https://cloud.tencent.com/document/api/1826/142834)
* [DescribeCloudNativeAPIGatewayConsumerList](https://cloud.tencent.com/document/api/1826/142833)
* [DescribeCloudNativeAPIGatewayLLMParamRewritesV2](https://cloud.tencent.com/document/api/1826/142841)
* [DescribeCloudNativeAPIGatewayMCPToolGroup](https://cloud.tencent.com/document/api/1826/142845)
* [DescribeCloudNativeAPIGatewayMCPToolGroupToolList](https://cloud.tencent.com/document/api/1826/142844)
* [ModifyCloudNativeAPIGateway](https://cloud.tencent.com/document/api/1826/142822)
* [ModifyCloudNativeAPIGatewayCertificate](https://cloud.tencent.com/document/api/1826/142821)
* [ModifyCloudNativeAPIGatewayLLMParamRewritesV2](https://cloud.tencent.com/document/api/1826/142840)
* [ModifyCloudNativeAPIGatewayMCPToolGroup](https://cloud.tencent.com/document/api/1826/142843)
* [RemoveAIGWAuthResourceFromConsumer](https://cloud.tencent.com/document/api/1826/142832)
* [RemoveAIGWConsumerAuthFromResource](https://cloud.tencent.com/document/api/1826/142831)
* [RemoveCloudNativeAPIGatewayAuthResourceFromConsumerGroup](https://cloud.tencent.com/document/api/1826/142830)
* [RemoveCloudNativeAPIGatewayToolsFromMCPToolGroup](https://cloud.tencent.com/document/api/1826/142842)

新增数据结构：

* [AIGWGroupToolItem](https://cloud.tencent.com/document/api/1826/133161#AIGWGroupToolItem)
* [AIGWLLMParamRewriteAction](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMParamRewriteAction)
* [AIGWLLMParamRewriteCondition](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMParamRewriteCondition)
* [AIGWLLMParamRewriteConfigV2](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMParamRewriteConfigV2)
* [AIGWLLMParamRewriteRuleV2](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMParamRewriteRuleV2)
* [AIGWToolGroup](https://cloud.tencent.com/document/api/1826/133161#AIGWToolGroup)
* [AIGWToolGroupToolListResult](https://cloud.tencent.com/document/api/1826/133161#AIGWToolGroupToolListResult)
* [CNAPIGwConsumerGroupList](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwConsumerGroupList)
* [CNAPIGwConsumerList](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwConsumerList)
* [CertificateInfo](https://cloud.tencent.com/document/api/1826/133161#CertificateInfo)
* [CloudNativeAPIGatewayNodeConfig](https://cloud.tencent.com/document/api/1826/133161#CloudNativeAPIGatewayNodeConfig)
* [CloudNativeAPIGatewayVpcConfig](https://cloud.tencent.com/document/api/1826/133161#CloudNativeAPIGatewayVpcConfig)
* [CreateCloudNativeAPIGatewayResult](https://cloud.tencent.com/document/api/1826/133161#CreateCloudNativeAPIGatewayResult)
* [DeleteCloudNativeAPIGatewayResult](https://cloud.tencent.com/document/api/1826/133161#DeleteCloudNativeAPIGatewayResult)
* [DescribeCloudNativeAPIGatewayResult](https://cloud.tencent.com/document/api/1826/133161#DescribeCloudNativeAPIGatewayResult)
* [InstancePort](https://cloud.tencent.com/document/api/1826/133161#InstancePort)
* [InstanceTagInfo](https://cloud.tencent.com/document/api/1826/133161#InstanceTagInfo)
* [InternetConfig](https://cloud.tencent.com/document/api/1826/133161#InternetConfig)
* [KongCertificate](https://cloud.tencent.com/document/api/1826/133161#KongCertificate)
* [KongCertificatesList](https://cloud.tencent.com/document/api/1826/133161#KongCertificatesList)
* [KongCertificatesPreview](https://cloud.tencent.com/document/api/1826/133161#KongCertificatesPreview)

### 第 20 次发布

发布时间：2026-12-23 01:27:04

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAIGWLLMAutoRouteRecommendation](https://cloud.tencent.com/document/api/1826/142617)
* [DeleteAIGWLLMCustomModel](https://cloud.tencent.com/document/api/1826/142616)

### 第 19 次发布

发布时间：2026-12-18 01:26:44

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAIGWMAG](https://cloud.tencent.com/document/api/1826/142424)
* [CreateCloudNativeAPIGatewayLLMModelPrice](https://cloud.tencent.com/document/api/1826/142429)
* [DeleteAIGWMAG](https://cloud.tencent.com/document/api/1826/142423)
* [DeleteCloudNativeAPIGatewayLLMModelPrice](https://cloud.tencent.com/document/api/1826/142428)
* [DescribeAIGWLLMModelBillingCatalogs](https://cloud.tencent.com/document/api/1826/142427)
* [DescribeAIGWMAG](https://cloud.tencent.com/document/api/1826/142422)
* [DescribeAIGWMAGList](https://cloud.tencent.com/document/api/1826/142421)
* [DescribeCloudNativeAPIGatewayLLMModelPriceList](https://cloud.tencent.com/document/api/1826/142426)
* [ModifyAIGWMAG](https://cloud.tencent.com/document/api/1826/142420)
* [ModifyCloudNativeAPIGatewayLLMModelPrice](https://cloud.tencent.com/document/api/1826/142425)

新增数据结构：

* [AIGWLLMModelBillingCatalog](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelBillingCatalog)
* [AIGWLLMModelBillingCatalogsResult](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelBillingCatalogsResult)
* [AIGWLLMModelBillingItemDefinition](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelBillingItemDefinition)
* [AIGWLLMModelPrice](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPrice)
* [AIGWLLMModelPriceBillingItem](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPriceBillingItem)
* [AIGWLLMModelPriceCreationResult](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPriceCreationResult)
* [AIGWLLMModelPriceListResult](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPriceListResult)
* [AIGWLLMModelPriceProvider](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPriceProvider)
* [AIGWLLMModelPriceTier](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMModelPriceTier)
* [AIGWMAGDetail](https://cloud.tencent.com/document/api/1826/133161#AIGWMAGDetail)
* [AIGWMAGInfo](https://cloud.tencent.com/document/api/1826/133161#AIGWMAGInfo)
* [AIGWMAGList](https://cloud.tencent.com/document/api/1826/133161#AIGWMAGList)
* [AIGWModelPriceDefaultPrice](https://cloud.tencent.com/document/api/1826/133161#AIGWModelPriceDefaultPrice)
* [AIGWModelPriceTimePeriodItem](https://cloud.tencent.com/document/api/1826/133161#AIGWModelPriceTimePeriodItem)
* [AIGWOfficialModelPriceItem](https://cloud.tencent.com/document/api/1826/133161#AIGWOfficialModelPriceItem)

### 第 18 次发布

发布时间：2026-12-09 01:27:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddCloudNativeAPIGatewayConsumerGroupAuth](https://cloud.tencent.com/document/api/1826/133126)

	* 新增入参：ModelScopes

* [CheckCloudNativeAPIGatewayAIQuotaConflict](https://cloud.tencent.com/document/api/1826/141818)

	* 新增入参：SubResourceType, UserScope, UserId

	* <font color="#dd0000">**修改入参**：</font>ResourceId

* [CreateCloudNativeAPIGatewayAIQuota](https://cloud.tencent.com/document/api/1826/141817)

	* 新增入参：QuotaCarryOverEnabled, QuotaCarryOverLimit, UserScope, UserId

	* <font color="#dd0000">**修改入参**：</font>ResourceId, Enabled, QuotaLimit

* [CreateCloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1826/133132)

	* 新增入参：CustomProviderId

* [CreateCloudNativeAPIGatewayMCPServer](https://cloud.tencent.com/document/api/1826/133160)

	* 新增入参：ResponseContentType, MappingConfig

* [CreateCloudNativeAPIGatewaySecretKey](https://cloud.tencent.com/document/api/1826/133141)

	* 新增入参：Validity

* [DescribeCloudNativeAPIGatewayAIQuotaList](https://cloud.tencent.com/document/api/1826/137924)

	* <font color="#dd0000">**修改入参**：</font>Offset

* [DescribeCloudNativeAPIGatewayMCPToolList](https://cloud.tencent.com/document/api/1826/133150)

	* 新增入参：Type

* [ModifyCloudNativeAPIGatewayAIQuota](https://cloud.tencent.com/document/api/1826/141813)

	* 新增入参：QuotaCarryOverEnabled, QuotaCarryOverLimit

	* <font color="#dd0000">**修改入参**：</font>QuotaType, PeriodUnit, QuotaLimit, Enabled

* [ModifyCloudNativeAPIGatewayAIServiceSource](https://cloud.tencent.com/document/api/1826/137927)

	* 新增出参：Result

* [ModifyCloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1826/133128)

	* 新增入参：CustomProviderId

* [ModifyCloudNativeAPIGatewayMCPServer](https://cloud.tencent.com/document/api/1826/133149)

	* 新增入参：ResponseContentType, MappingConfig


新增数据结构：

* [AIGWAISourceProbeInfo](https://cloud.tencent.com/document/api/1826/133161#AIGWAISourceProbeInfo)
* [AIGWAllowedModel](https://cloud.tencent.com/document/api/1826/133161#AIGWAllowedModel)
* [AIGWAutoRouteConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWAutoRouteConfig)
* [AIGWAutoRouteRule](https://cloud.tencent.com/document/api/1826/133161#AIGWAutoRouteRule)
* [AIGWDBMappingConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWDBMappingConfig)
* [AIGWIntentRouteTarget](https://cloud.tencent.com/document/api/1826/133161#AIGWIntentRouteTarget)
* [AIGWMCPToolDBConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWMCPToolDBConfig)
* [AIGWMCPToolDBParam](https://cloud.tencent.com/document/api/1826/133161#AIGWMCPToolDBParam)
* [AIGWModelTimeWindow](https://cloud.tencent.com/document/api/1826/133161#AIGWModelTimeWindow)
* [AIGWModifyAIServiceSourceResult](https://cloud.tencent.com/document/api/1826/133161#AIGWModifyAIServiceSourceResult)
* [AIGWRouteSessionAffinityConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWRouteSessionAffinityConfig)
* [AIGWTimeWindowConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWTimeWindowConfig)
* [AIGWTimeWindowRule](https://cloud.tencent.com/document/api/1826/133161#AIGWTimeWindowRule)
* [APIKeyValidity](https://cloud.tencent.com/document/api/1826/133161#APIKeyValidity)

修改数据结构：

* [AIGWAuthModelScopeItem](https://cloud.tencent.com/document/api/1826/133161#AIGWAuthModelScopeItem)

	* 新增成员：EffectiveAllowedModels

* [AIGWConsumerModelScope](https://cloud.tencent.com/document/api/1826/133161#AIGWConsumerModelScope)

	* 新增成员：AllowedModels

* [AIGWHealthCheckSetting](https://cloud.tencent.com/document/api/1826/133161#AIGWHealthCheckSetting)

	* 新增成员：HealthyHttpStatusRanges, HealthyHttpStatuses, HealthyStatusMode

* [AIGWIntentRouteRule](https://cloud.tencent.com/document/api/1826/133161#AIGWIntentRouteRule)

	* 新增成员：Target

* [AIGWLLMTokenUsageItem](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMTokenUsageItem)

	* 新增成员：UserId

* [AIGWMCPRoute](https://cloud.tencent.com/document/api/1826/133161#AIGWMCPRoute)

	* 新增成员：Description

* [AIGWMCPServer](https://cloud.tencent.com/document/api/1826/133161#AIGWMCPServer)

	* 新增成员：ResponseContentType, MappingConfig

* [AIGWModelScope](https://cloud.tencent.com/document/api/1826/133161#AIGWModelScope)

	* 新增成员：AllowedModels, TimeWindow, ModelTimeWindows

* [AIGWQuota](https://cloud.tencent.com/document/api/1826/133161#AIGWQuota)

	* 新增成员：QuotaCarryOverEnabled, QuotaCarryOverLimit, QuotaCarryInAmount, EffectiveLimit, UsageStatus, UserScope, UserId

* [AIGWQuotaDetail](https://cloud.tencent.com/document/api/1826/133161#AIGWQuotaDetail)

	* 新增成员：QuotaCarryOverEnabled, QuotaCarryOverLimit, QuotaCarryInAmount, EffectiveLimit, Scope, SubResourceType, SubResourceCount, UsageStatus, UserScope, UserId

* [AIGWQuotaRelationListItem](https://cloud.tencent.com/document/api/1826/133161#AIGWQuotaRelationListItem)

	* 新增成员：Scope, SubResourceType, SubResourceCount, ExceedPercentage, SetExceedPercentage, QuotaCarryOverEnabled, QuotaCarryOverLimit, QuotaCarryInAmount, EffectiveLimit

* [AutoSecretKey](https://cloud.tencent.com/document/api/1826/133161#AutoSecretKey)

	* 新增成员：Validity

* [CNAPIGwAIServiceSource](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwAIServiceSource)

	* 新增成员：ProbeVersion

* [CNAPIGwAIServiceSourceInfo](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwAIServiceSourceInfo)

	* 新增成员：Region

* [CNAPIGwConsumer](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwConsumer)

	* 新增成员：ModelScope, EffectiveAllowedModels, ConsumerInheritModelScope

* [CNAPIGwConsumerGroup](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwConsumerGroup)

	* 新增成员：ModelScope, EffectiveAllowedModels

* [CNAPIGwCreateCommonResult](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwCreateCommonResult)

	* 新增成员：Probe

* [CNAPIGwMCPTool](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwMCPTool)

	* 新增成员：Type, DatabaseConfig

* [CNAPIGwSecretKey](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwSecretKey)

	* 新增成员：ExpireTime, ExpireDate, ExpireTimeZone, ReminderDays, ExpireVersion, ExpirationStatus, ExpirationSyncStatus, DisableReason, RecoveryTime, CanRevealSecretValue

* [CNAPIGwSecretKeyList](https://cloud.tencent.com/document/api/1826/133161#CNAPIGwSecretKeyList)

	* 新增成员：ExpiringSoonCount

* [CloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1826/133161#CloudNativeAPIGatewayLLMModelService)

	* 新增成员：CustomProviderId

* [CloudNativeAPIGatewayLLMModelServiceRoute](https://cloud.tencent.com/document/api/1826/133161#CloudNativeAPIGatewayLLMModelServiceRoute)

	* 新增成员：RouteSessionAffinityConfig, AutoRouteConfig, CaseInsensitive


### 第 17 次发布

发布时间：2026-12-04 01:27:07

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ApplyCloudNativeAPIGatewayLLMCache](https://cloud.tencent.com/document/api/1826/141823)
* [CheckCloudNativeAPIGatewayAIQuotaConflict](https://cloud.tencent.com/document/api/1826/141818)
* [CreateCloudNativeAPIGatewayAIQuota](https://cloud.tencent.com/document/api/1826/141817)
* [DeleteCloudNativeAPIGatewayAIQuota](https://cloud.tencent.com/document/api/1826/141816)
* [DeleteCloudNativeAPIGatewayLLMCache](https://cloud.tencent.com/document/api/1826/141822)
* [DescribeAIGWConsumerGroupAIQuotaAllocation](https://cloud.tencent.com/document/api/1826/141815)
* [DescribeAIGWConsumerGroupAIQuotaList](https://cloud.tencent.com/document/api/1826/141814)
* [DescribeCloudNativeAPIGatewayLLMCache](https://cloud.tencent.com/document/api/1826/141821)
* [DescribeCloudNativeAPIGatewayLLMCacheList](https://cloud.tencent.com/document/api/1826/141820)
* [DescribeCloudNativeAPIGatewayLLMCacheOverview](https://cloud.tencent.com/document/api/1826/141819)
* [ModifyCloudNativeAPIGatewayAIQuota](https://cloud.tencent.com/document/api/1826/141813)

新增数据结构：

* [AIGWCommonResult](https://cloud.tencent.com/document/api/1826/133161#AIGWCommonResult)
* [AIGWConsumerGroupAIQuotaAllocationResult](https://cloud.tencent.com/document/api/1826/133161#AIGWConsumerGroupAIQuotaAllocationResult)
* [AIGWConsumerGroupAIQuotaListResult](https://cloud.tencent.com/document/api/1826/133161#AIGWConsumerGroupAIQuotaListResult)
* [AIGWESConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWESConfig)
* [AIGWExactCacheConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWExactCacheConfig)
* [AIGWLLMCacheConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMCacheConfig)
* [AIGWLLMCacheConfigList](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMCacheConfigList)
* [AIGWLLMCacheConfigStatistics](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMCacheConfigStatistics)
* [AIGWModifyAIQuotaResult](https://cloud.tencent.com/document/api/1826/133161#AIGWModifyAIQuotaResult)
* [AIGWQuotaAlarmStatistics](https://cloud.tencent.com/document/api/1826/133161#AIGWQuotaAlarmStatistics)
* [AIGWQuotaRelationListItem](https://cloud.tencent.com/document/api/1826/133161#AIGWQuotaRelationListItem)
* [AIGWSemanticCacheConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWSemanticCacheConfig)
* [AIGWVDBConfig](https://cloud.tencent.com/document/api/1826/133161#AIGWVDBConfig)

### 第 16 次发布

发布时间：2026-11-23 01:28:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAIGWLLMModelAPIIPRestriction](https://cloud.tencent.com/document/api/1826/141190)
* [ModifyAIGWLLMModelAPIIPRestriction](https://cloud.tencent.com/document/api/1826/141189)

新增数据结构：

* [AIGWLLMIPRestrictionResult](https://cloud.tencent.com/document/api/1826/133161#AIGWLLMIPRestrictionResult)



## 配置审计(config) 版本：2022-08-02

### 第 15 次发布

发布时间：2026-12-04 01:28:06

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeSystemCompliancePack](https://cloud.tencent.com/document/api/1579/129745)

	* 新增出参：CompliancePackNameEn, DescriptionEn


修改数据结构：

* [CompliancePackRuleForManage](https://cloud.tencent.com/document/api/1579/101783#CompliancePackRuleForManage)

	* 新增成员：DescriptionEn, RuleNameEn

* [ConfigResource](https://cloud.tencent.com/document/api/1579/101783#ConfigResource)

	* 新增成员：LinkUrl, ResourceTypeNameEn, ProductNameEn

* [SystemCompliancePack](https://cloud.tencent.com/document/api/1579/101783#SystemCompliancePack)

	* 新增成员：CompliancePackNameEn, DescriptionEn

* [SystemConfigRule](https://cloud.tencent.com/document/api/1579/101783#SystemConfigRule)

	* 新增成员：RuleNameEn, LabelEn, DescriptionEn

* [UserConfigResource](https://cloud.tencent.com/document/api/1579/101783#UserConfigResource)

	* 新增成员：ResourceTypeNameEn, ProductNameEn




## 云安全中心(csip) 版本：2022-11-21

### 第 136 次发布

发布时间：2026-12-31 01:28:24

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [PublicAssetInfo](https://cloud.tencent.com/document/api/664/90825#PublicAssetInfo)

	* 新增成员：DNSCheckStatus

* [UserItem](https://cloud.tencent.com/document/api/664/90825#UserItem)

	* 新增成员：IsExpireWithinOneMonth, ManagerHasOrder, IsSelfBoughtExpired


### 第 135 次发布

发布时间：2026-12-30 01:28:41

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ClusterListItem](https://cloud.tencent.com/document/api/664/90825#ClusterListItem)


### 第 134 次发布

发布时间：2026-12-29 01:28:23

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BatchModifyImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/143006)
* [BatchModifyImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/143005)
* [BatchModifyLocalImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142980)
* [BatchModifyLocalImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142979)
* [BatchModifyLocalImageTimedScanTaskConfig](https://cloud.tencent.com/document/api/664/142978)
* [BatchModifyLocalImageVirusWhitelist](https://cloud.tencent.com/document/api/664/142977)
* [BatchModifyLocalImageVulWhitelist](https://cloud.tencent.com/document/api/664/142976)
* [CreateImageAssociatedSuperNodeListExportJob](https://cloud.tencent.com/document/api/664/143004)
* [CreateImageBuildRiskListExportJob](https://cloud.tencent.com/document/api/664/143003)
* [CreateImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/143002)
* [CreateImageCICDAccessToken](https://cloud.tencent.com/document/api/664/143001)
* [CreateImageSensitiveFileListExportJob](https://cloud.tencent.com/document/api/664/143000)
* [CreateImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142999)
* [CreateLocalImageAssetComponentListExportJob](https://cloud.tencent.com/document/api/664/142975)
* [CreateLocalImageAssetComponentRelatedImageListExportJob](https://cloud.tencent.com/document/api/664/142974)
* [CreateLocalImageAssetListExportJob](https://cloud.tencent.com/document/api/664/142973)
* [CreateLocalImageAssociatedClusterListExportJob](https://cloud.tencent.com/document/api/664/142972)
* [CreateLocalImageAssociatedContainerListExportJob](https://cloud.tencent.com/document/api/664/142971)
* [CreateLocalImageAssociatedHostListExportJob](https://cloud.tencent.com/document/api/664/142970)
* [CreateLocalImageAssociatedSuperNodeListExportJob](https://cloud.tencent.com/document/api/664/142969)
* [CreateLocalImageBuildRiskListExportJob](https://cloud.tencent.com/document/api/664/142968)
* [CreateLocalImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142967)
* [CreateLocalImageComponentListExportJob](https://cloud.tencent.com/document/api/664/142966)
* [CreateLocalImageScanTask](https://cloud.tencent.com/document/api/664/142965)
* [CreateLocalImageSensitiveFileListExportJob](https://cloud.tencent.com/document/api/664/142964)
* [CreateLocalImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142963)
* [CreateLocalImageSyncTask](https://cloud.tencent.com/document/api/664/142962)
* [CreateLocalImageTimedScanTaskConfig](https://cloud.tencent.com/document/api/664/142961)
* [CreateLocalImageVirusListExportJob](https://cloud.tencent.com/document/api/664/142960)
* [CreateLocalImageVirusWhitelist](https://cloud.tencent.com/document/api/664/142959)
* [CreateLocalImageVulListExportJob](https://cloud.tencent.com/document/api/664/142958)
* [CreateLocalImageVulSummaryListExportJob](https://cloud.tencent.com/document/api/664/142957)
* [CreateLocalImageVulWhitelist](https://cloud.tencent.com/document/api/664/142956)
* [DeleteImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142998)
* [DeleteImageCICDAccessToken](https://cloud.tencent.com/document/api/664/142997)
* [DeleteImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142996)
* [DeleteLocalImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142955)
* [DeleteLocalImageScanTask](https://cloud.tencent.com/document/api/664/142954)
* [DeleteLocalImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142953)
* [DeleteLocalImageTimedScanTaskConfig](https://cloud.tencent.com/document/api/664/142952)
* [DeleteLocalImageVirusWhitelist](https://cloud.tencent.com/document/api/664/142951)
* [DeleteLocalImageVulWhitelist](https://cloud.tencent.com/document/api/664/142950)
* [DescribeClusterDefendQuotaInfo](https://cloud.tencent.com/document/api/664/143008)
* [DescribeHostImageList](https://cloud.tencent.com/document/api/664/143007)
* [DescribeImageAssociatedSuperNodeList](https://cloud.tencent.com/document/api/664/142995)
* [DescribeImageBuildRiskDetail](https://cloud.tencent.com/document/api/664/142994)
* [DescribeImageBuildRiskList](https://cloud.tencent.com/document/api/664/142993)
* [DescribeImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142992)
* [DescribeImageCICDAccessTokenList](https://cloud.tencent.com/document/api/664/142991)
* [DescribeImageSensitiveFileCategoryList](https://cloud.tencent.com/document/api/664/142990)
* [DescribeImageSensitiveFileDetail](https://cloud.tencent.com/document/api/664/142989)
* [DescribeImageSensitiveFileList](https://cloud.tencent.com/document/api/664/142988)
* [DescribeImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142987)
* [DescribeLocalImageAssetComponentList](https://cloud.tencent.com/document/api/664/142949)
* [DescribeLocalImageAssetComponentRelatedImageList](https://cloud.tencent.com/document/api/664/142948)
* [DescribeLocalImageAssetDetail](https://cloud.tencent.com/document/api/664/142947)
* [DescribeLocalImageAssetList](https://cloud.tencent.com/document/api/664/142946)
* [DescribeLocalImageAssetOverview](https://cloud.tencent.com/document/api/664/142945)
* [DescribeLocalImageAssociatedAssetCount](https://cloud.tencent.com/document/api/664/142944)
* [DescribeLocalImageAssociatedClusterList](https://cloud.tencent.com/document/api/664/142943)
* [DescribeLocalImageAssociatedContainerList](https://cloud.tencent.com/document/api/664/142942)
* [DescribeLocalImageAssociatedHostList](https://cloud.tencent.com/document/api/664/142941)
* [DescribeLocalImageAssociatedSuperNodeList](https://cloud.tencent.com/document/api/664/142940)
* [DescribeLocalImageBuildRiskList](https://cloud.tencent.com/document/api/664/142939)
* [DescribeLocalImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142938)
* [DescribeLocalImageComponentList](https://cloud.tencent.com/document/api/664/142937)
* [DescribeLocalImageLastSyncTime](https://cloud.tencent.com/document/api/664/142936)
* [DescribeLocalImageLayerList](https://cloud.tencent.com/document/api/664/142935)
* [DescribeLocalImageScanSubTaskList](https://cloud.tencent.com/document/api/664/142934)
* [DescribeLocalImageScanTaskList](https://cloud.tencent.com/document/api/664/142933)
* [DescribeLocalImageSensitiveFileDetail](https://cloud.tencent.com/document/api/664/142932)
* [DescribeLocalImageSensitiveFileList](https://cloud.tencent.com/document/api/664/142931)
* [DescribeLocalImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142930)
* [DescribeLocalImageTimedScanTaskConfig](https://cloud.tencent.com/document/api/664/142929)
* [DescribeLocalImageTimedScanTaskPreview](https://cloud.tencent.com/document/api/664/142928)
* [DescribeLocalImageVirusList](https://cloud.tencent.com/document/api/664/142927)
* [DescribeLocalImageVirusWhitelist](https://cloud.tencent.com/document/api/664/142926)
* [DescribeLocalImageVulList](https://cloud.tencent.com/document/api/664/142925)
* [DescribeLocalImageVulSummaryList](https://cloud.tencent.com/document/api/664/142924)
* [DescribeLocalImageVulWhitelist](https://cloud.tencent.com/document/api/664/142923)
* [DescribeLogAnalysisSearch](https://cloud.tencent.com/document/api/664/142981)
* [DescribePostPayStatus](https://cloud.tencent.com/document/api/664/142915)
* [DescribeShareQuotaInfo](https://cloud.tencent.com/document/api/664/142985)
* [DescribeSkillScanUsageStat](https://cloud.tencent.com/document/api/664/143009)
* [DescribeUserImageScanInfoList](https://cloud.tencent.com/document/api/664/142914)
* [DescribeUserNetScanInfoList](https://cloud.tencent.com/document/api/664/142913)
* [ModifyImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142983)
* [ModifyImageCICDAccessToken](https://cloud.tencent.com/document/api/664/142986)
* [ModifyImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142982)
* [ModifyLocalImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/142922)
* [ModifyLocalImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/142921)
* [ModifyLocalImageTimedScanTaskConfig](https://cloud.tencent.com/document/api/664/142920)
* [ModifyLocalImageVirusWhitelist](https://cloud.tencent.com/document/api/664/142919)
* [ModifyLocalImageVulWhitelist](https://cloud.tencent.com/document/api/664/142918)
* [ModifyShareQuota](https://cloud.tencent.com/document/api/664/142984)
* [StopLocalImageScanTask](https://cloud.tencent.com/document/api/664/142917)

新增数据结构：

* [ClusterDefendQuotaGroup](https://cloud.tencent.com/document/api/664/90825#ClusterDefendQuotaGroup)
* [ClusterDefendQuotaPool](https://cloud.tencent.com/document/api/664/90825#ClusterDefendQuotaPool)
* [ClusterDefendQuotaShareApp](https://cloud.tencent.com/document/api/664/90825#ClusterDefendQuotaShareApp)
* [ImageAssociatedCluster](https://cloud.tencent.com/document/api/664/90825#ImageAssociatedCluster)
* [ImageAssociatedSuperNode](https://cloud.tencent.com/document/api/664/90825#ImageAssociatedSuperNode)
* [ImageBuildRisk](https://cloud.tencent.com/document/api/664/90825#ImageBuildRisk)
* [ImageBuildRiskDetail](https://cloud.tencent.com/document/api/664/90825#ImageBuildRiskDetail)
* [ImageBuildRiskWhitelist](https://cloud.tencent.com/document/api/664/90825#ImageBuildRiskWhitelist)
* [ImageCICDAccessToken](https://cloud.tencent.com/document/api/664/90825#ImageCICDAccessToken)
* [ImageSensitiveFile](https://cloud.tencent.com/document/api/664/90825#ImageSensitiveFile)
* [ImageSensitiveFileCategoryItem](https://cloud.tencent.com/document/api/664/90825#ImageSensitiveFileCategoryItem)
* [ImageSensitiveFileDetail](https://cloud.tencent.com/document/api/664/90825#ImageSensitiveFileDetail)
* [ImageSensitiveFileMatchDetail](https://cloud.tencent.com/document/api/664/90825#ImageSensitiveFileMatchDetail)
* [ImageSensitiveFileWhitelist](https://cloud.tencent.com/document/api/664/90825#ImageSensitiveFileWhitelist)
* [LocalAssetComponent](https://cloud.tencent.com/document/api/664/90825#LocalAssetComponent)
* [LocalImageAssetDetail](https://cloud.tencent.com/document/api/664/90825#LocalImageAssetDetail)
* [LocalImageAssetInfo](https://cloud.tencent.com/document/api/664/90825#LocalImageAssetInfo)
* [LocalImageAssociatedAssetCount](https://cloud.tencent.com/document/api/664/90825#LocalImageAssociatedAssetCount)
* [LocalImageBuildRisk](https://cloud.tencent.com/document/api/664/90825#LocalImageBuildRisk)
* [LocalImageLayer](https://cloud.tencent.com/document/api/664/90825#LocalImageLayer)
* [LocalImageListItem](https://cloud.tencent.com/document/api/664/90825#LocalImageListItem)
* [LocalImageScanSubTaskInfo](https://cloud.tencent.com/document/api/664/90825#LocalImageScanSubTaskInfo)
* [LocalImageScanTaskInfo](https://cloud.tencent.com/document/api/664/90825#LocalImageScanTaskInfo)
* [LocalImageSensitiveFile](https://cloud.tencent.com/document/api/664/90825#LocalImageSensitiveFile)
* [LocalImageSensitiveFileDetail](https://cloud.tencent.com/document/api/664/90825#LocalImageSensitiveFileDetail)
* [LocalImageTimedScanTaskInfo](https://cloud.tencent.com/document/api/664/90825#LocalImageTimedScanTaskInfo)
* [LocalImageVirus](https://cloud.tencent.com/document/api/664/90825#LocalImageVirus)
* [LocalImageVul](https://cloud.tencent.com/document/api/664/90825#LocalImageVul)
* [LocalImageVulSummary](https://cloud.tencent.com/document/api/664/90825#LocalImageVulSummary)
* [LocalTimedScanTaskPreviewInfo](https://cloud.tencent.com/document/api/664/90825#LocalTimedScanTaskPreviewInfo)
* [ModifyShareQuotaModule](https://cloud.tencent.com/document/api/664/90825#ModifyShareQuotaModule)
* [ModifyShareQuotaModuleResult](https://cloud.tencent.com/document/api/664/90825#ModifyShareQuotaModuleResult)
* [PostPayResourceInfo](https://cloud.tencent.com/document/api/664/90825#PostPayResourceInfo)
* [ShareQuotaAppInfo](https://cloud.tencent.com/document/api/664/90825#ShareQuotaAppInfo)
* [ShareQuotaModuleInfo](https://cloud.tencent.com/document/api/664/90825#ShareQuotaModuleInfo)
* [SkippedAppInfo](https://cloud.tencent.com/document/api/664/90825#SkippedAppInfo)
* [UserImageScanInfo](https://cloud.tencent.com/document/api/664/90825#UserImageScanInfo)
* [UserNetScanInfo](https://cloud.tencent.com/document/api/664/90825#UserNetScanInfo)

### 第 133 次发布

发布时间：2026-12-28 01:29:34

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeLogAnalysisCLSDelivery](https://cloud.tencent.com/document/api/664/142730)

	* 新增出参：SourceAppIds, CLSConfig, DeliveryCategories, TotalCount


新增数据结构：

* [CLSConfigDetailV2](https://cloud.tencent.com/document/api/664/90825#CLSConfigDetailV2)

### 第 132 次发布

发布时间：2026-12-25 01:30:54

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DeleteCosAkAsset](https://cloud.tencent.com/document/api/664/131694)

	* 新增入参：MemberId

* [DeleteCosPolicy](https://cloud.tencent.com/document/api/664/131693)

	* 新增入参：MemberId

* [DescribeCosActionList](https://cloud.tencent.com/document/api/664/131689)

	* 新增入参：MemberId

* [DescribeCosAuditAppIdList](https://cloud.tencent.com/document/api/664/131682)

	* 新增入参：MemberId

* [DescribeCosAuditDictionaryList](https://cloud.tencent.com/document/api/664/131681)

	* 新增入参：MemberId

* [DescribeCosAuditPayInfo](https://cloud.tencent.com/document/api/664/131680)

	* 新增入参：MemberId

* [DescribeIpInvokeRecord](https://cloud.tencent.com/document/api/664/131664)

	* 新增入参：MemberId

* [ModifyAlarmRiskStatus](https://cloud.tencent.com/document/api/664/131658)

	* 新增入参：MemberId

* [ModifyCosAuditBucketMonitorStatus](https://cloud.tencent.com/document/api/664/134143)

	* 新增入参：MemberId

* [ModifyCosAuditMonitorAccount](https://cloud.tencent.com/document/api/664/131657)

	* 新增入参：MemberId

* [ModifyCosAuditObjectIdentifyStatus](https://cloud.tencent.com/document/api/664/133803)

	* 新增入参：MemberId

* [ModifyCosAuditObjectSampleRate](https://cloud.tencent.com/document/api/664/133802)

	* 新增入参：MemberId

* [ModifyCosMarkInfo](https://cloud.tencent.com/document/api/664/131656)

	* 新增入参：MemberId

* [ModifyPolicyStatus](https://cloud.tencent.com/document/api/664/131655)

	* 新增入参：MemberId


### 第 131 次发布

发布时间：2026-12-24 01:29:25

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCLSRegions](https://cloud.tencent.com/document/api/664/142737)
* [DescribeLogAnalysisAccessOrganization](https://cloud.tencent.com/document/api/664/142736)
* [DescribeLogAnalysisAccessSyncList](https://cloud.tencent.com/document/api/664/142735)
* [DescribeLogAnalysisAccessSyncTask](https://cloud.tencent.com/document/api/664/142734)
* [DescribeLogAnalysisCLSDelivery](https://cloud.tencent.com/document/api/664/142730)
* [DescribeLogAnalysisCategoryTree](https://cloud.tencent.com/document/api/664/142733)
* [DescribeLogAnalysisKafkaDelivery](https://cloud.tencent.com/document/api/664/142729)
* [DescribeLogAnalysisKafkaInstances](https://cloud.tencent.com/document/api/664/142728)
* [DescribeLogAnalysisKafkaRouters](https://cloud.tencent.com/document/api/664/142727)
* [DescribeLogAnalysisKafkaTopics](https://cloud.tencent.com/document/api/664/142726)
* [DescribeLogAnalysisPayInfo](https://cloud.tencent.com/document/api/664/142725)
* [DescribeLogAnalysisSplunkDelivery](https://cloud.tencent.com/document/api/664/142732)
* [DescribeOrganizationAutoShareConfig](https://cloud.tencent.com/document/api/664/142739)
* [DescribeUserSecurityLakeInfoList](https://cloud.tencent.com/document/api/664/142722)
* [DescribeVulFixSnapshotPreCheck](https://cloud.tencent.com/document/api/664/142723)
* [ModifyDisableShareSecurityLake](https://cloud.tencent.com/document/api/664/142721)
* [ModifyEnableShareSecurityLake](https://cloud.tencent.com/document/api/664/142720)
* [ModifyLogAnalysisDeliverySwitch](https://cloud.tencent.com/document/api/664/142724)
* [ModifyOrganizationAutoShareConfig](https://cloud.tencent.com/document/api/664/142738)
* [ModifySandboxAutoHookSwitch](https://cloud.tencent.com/document/api/664/142740)
* [SyncLogAnalysisAccessConfig](https://cloud.tencent.com/document/api/664/142731)

修改接口：

* [DescribeLogAnalysisAccessConfig](https://cloud.tencent.com/document/api/664/142211)

	* 新增出参：ActiveVersion, ConfigLogAccessList

* [ModifyLogAnalysisAccessConfig](https://cloud.tencent.com/document/api/664/142282)

	* 新增出参：ReturnCode


新增数据结构：

* [AutoShareModule](https://cloud.tencent.com/document/api/664/90825#AutoShareModule)
* [AutoShareOwnerAccount](https://cloud.tencent.com/document/api/664/90825#AutoShareOwnerAccount)
* [CLSRegionGroupInfo](https://cloud.tencent.com/document/api/664/90825#CLSRegionGroupInfo)
* [CLSRegionInfo](https://cloud.tencent.com/document/api/664/90825#CLSRegionInfo)
* [KafkaInstanceItem](https://cloud.tencent.com/document/api/664/90825#KafkaInstanceItem)
* [KafkaTopicItem](https://cloud.tencent.com/document/api/664/90825#KafkaTopicItem)
* [LogAccessSyncResult](https://cloud.tencent.com/document/api/664/90825#LogAccessSyncResult)
* [LogAnalysisPayItem](https://cloud.tencent.com/document/api/664/90825#LogAnalysisPayItem)
* [LogAnalysisProductCategory](https://cloud.tencent.com/document/api/664/90825#LogAnalysisProductCategory)
* [OrganizationLogAccessFilter](https://cloud.tencent.com/document/api/664/90825#OrganizationLogAccessFilter)
* [OrganizationLogAccessFilterItem](https://cloud.tencent.com/document/api/664/90825#OrganizationLogAccessFilterItem)
* [OrganizationUserLogAccess](https://cloud.tencent.com/document/api/664/90825#OrganizationUserLogAccess)
* [ProductAccessStatus](https://cloud.tencent.com/document/api/664/90825#ProductAccessStatus)
* [RouterConfigItem](https://cloud.tencent.com/document/api/664/90825#RouterConfigItem)
* [SyncAccessConfig](https://cloud.tencent.com/document/api/664/90825#SyncAccessConfig)
* [UserSecurityLakeInfo](https://cloud.tencent.com/document/api/664/90825#UserSecurityLakeInfo)
* [VipConfigItem](https://cloud.tencent.com/document/api/664/90825#VipConfigItem)
* [VulFixSnapshotPreCheckItem](https://cloud.tencent.com/document/api/664/90825#VulFixSnapshotPreCheckItem)

### 第 130 次发布

发布时间：2026-12-23 01:28:43

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAgentRunModePolicy](https://cloud.tencent.com/document/api/664/142636)
* [DescribeAgentSecurityConfig](https://cloud.tencent.com/document/api/664/142633)
* [DescribeCFGRiskClassifyTrend](https://cloud.tencent.com/document/api/664/142643)
* [DescribeLogAnalysisAccessAutoSyncConfig](https://cloud.tencent.com/document/api/664/142630)
* [DescribeLogAnalysisStorageLanguage](https://cloud.tencent.com/document/api/664/142629)
* [DescribeLogAnalysisStoreRegion](https://cloud.tencent.com/document/api/664/142628)
* [DescribeNetScanQuotaInfo](https://cloud.tencent.com/document/api/664/142638)
* [DescribeNetScanVulRiskDetail](https://cloud.tencent.com/document/api/664/142620)
* [DescribeRiskCenterScanPlans](https://cloud.tencent.com/document/api/664/142619)
* [DescribeRiskRuleParams](https://cloud.tencent.com/document/api/664/142642)
* [DescribeScanTaskStatus](https://cloud.tencent.com/document/api/664/142641)
* [DescribeSecurityGroupBindCVMs](https://cloud.tencent.com/document/api/664/142640)
* [ModifyAgentRunModePolicy](https://cloud.tencent.com/document/api/664/142635)
* [ModifyAgentSecurityConfig](https://cloud.tencent.com/document/api/664/142632)
* [ModifyLogAnalysisAccessAutoSyncConfig](https://cloud.tencent.com/document/api/664/142627)
* [ModifyLogAnalysisCLSDeliveryConfig](https://cloud.tencent.com/document/api/664/142626)
* [ModifyLogAnalysisKafkaDeliveryConfig](https://cloud.tencent.com/document/api/664/142623)
* [ModifyLogAnalysisKafkaDeliveryDetail](https://cloud.tencent.com/document/api/664/142622)
* [ModifyLogAnalysisSplunkDeliveryConfig](https://cloud.tencent.com/document/api/664/142625)
* [ModifyLogAnalysisStorageLanguage](https://cloud.tencent.com/document/api/664/142624)
* [ModifyRiskRuleParams](https://cloud.tencent.com/document/api/664/142639)

新增数据结构：

* [CFGRiskClassifyTrendItem](https://cloud.tencent.com/document/api/664/90825#CFGRiskClassifyTrendItem)
* [CFGRiskTrendPoint](https://cloud.tencent.com/document/api/664/90825#CFGRiskTrendPoint)
* [CsipRunModeCustomPolicyInfo](https://cloud.tencent.com/document/api/664/90825#CsipRunModeCustomPolicyInfo)
* [CsipRunModeCustomPolicyInput](https://cloud.tencent.com/document/api/664/90825#CsipRunModeCustomPolicyInput)
* [CsipRunModePolicyMachine](https://cloud.tencent.com/document/api/664/90825#CsipRunModePolicyMachine)
* [KafkaConfigDetailV2](https://cloud.tencent.com/document/api/664/90825#KafkaConfigDetailV2)
* [LogAnalysisDeliveryConfig](https://cloud.tencent.com/document/api/664/90825#LogAnalysisDeliveryConfig)
* [LogAnalysisSplunkConfig](https://cloud.tencent.com/document/api/664/90825#LogAnalysisSplunkConfig)
* [LogAnalysisStorageLanguageEntry](https://cloud.tencent.com/document/api/664/90825#LogAnalysisStorageLanguageEntry)
* [NetScanVulRiskItem](https://cloud.tencent.com/document/api/664/90825#NetScanVulRiskItem)
* [RiskCenterScanPlanItem](https://cloud.tencent.com/document/api/664/90825#RiskCenterScanPlanItem)
* [RiskRuleAccountParams](https://cloud.tencent.com/document/api/664/90825#RiskRuleAccountParams)
* [RiskRuleParamField](https://cloud.tencent.com/document/api/664/90825#RiskRuleParamField)
* [RiskRuleParamOption](https://cloud.tencent.com/document/api/664/90825#RiskRuleParamOption)
* [TaskFailedReason](https://cloud.tencent.com/document/api/664/90825#TaskFailedReason)

### 第 129 次发布

发布时间：2026-12-22 01:28:34

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeBruteAttackConfigEDR](https://cloud.tencent.com/document/api/664/142589)
* [DescribeRiskLoginDetectConfigEDR](https://cloud.tencent.com/document/api/664/142588)
* [ModifyBruteAttackConfigEDR](https://cloud.tencent.com/document/api/664/142587)
* [ModifyRiskLoginDetectConfigEDR](https://cloud.tencent.com/document/api/664/142586)

修改接口：

* [CreateVulFixTask](https://cloud.tencent.com/document/api/664/135832)

	* 新增入参：SkipSnapshotInstanceIds


新增数据结构：

* [BruteAttackConfigRuleEDR](https://cloud.tencent.com/document/api/664/90825#BruteAttackConfigRuleEDR)
* [BruteAttackConfigRuleEDRInput](https://cloud.tencent.com/document/api/664/90825#BruteAttackConfigRuleEDRInput)

修改数据结构：

* [AiScheduleInfo](https://cloud.tencent.com/document/api/664/90825#AiScheduleInfo)

	* 新增成员：ScheduleType, ConfigId

* [AiScheduleTaskInfo](https://cloud.tencent.com/document/api/664/90825#AiScheduleTaskInfo)

	* 新增成员：ScheduleType


### 第 128 次发布

发布时间：2026-12-21 01:28:12

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ImageAssociatedContainer](https://cloud.tencent.com/document/api/664/90825#ImageAssociatedContainer)

	* 新增成员：ContainerStatus


### 第 127 次发布

发布时间：2026-12-15 01:30:11

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAIAgentHostList](https://cloud.tencent.com/document/api/664/142321)
* [DescribeAIAgentOverview](https://cloud.tencent.com/document/api/664/142320)

新增数据结构：

* [AIAgentAgentInfo](https://cloud.tencent.com/document/api/664/90825#AIAgentAgentInfo)
* [AIAgentHost](https://cloud.tencent.com/document/api/664/90825#AIAgentHost)
* [AIAgentHostSandbox](https://cloud.tencent.com/document/api/664/90825#AIAgentHostSandbox)
* [AIAgentMachineInfo](https://cloud.tencent.com/document/api/664/90825#AIAgentMachineInfo)
* [AIAgentStat](https://cloud.tencent.com/document/api/664/90825#AIAgentStat)
* [CredStat](https://cloud.tencent.com/document/api/664/90825#CredStat)
* [SandboxHostStat](https://cloud.tencent.com/document/api/664/90825#SandboxHostStat)
* [SandboxStat](https://cloud.tencent.com/document/api/664/90825#SandboxStat)
* [SkillHostStat](https://cloud.tencent.com/document/api/664/90825#SkillHostStat)
* [SkillScanStat](https://cloud.tencent.com/document/api/664/90825#SkillScanStat)

### 第 126 次发布

发布时间：2026-12-14 01:28:47

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyLogAnalysisAccessConfig](https://cloud.tencent.com/document/api/664/142282)

新增数据结构：

* [LogAccessSourceEntry](https://cloud.tencent.com/document/api/664/90825#LogAccessSourceEntry)

### 第 125 次发布

发布时间：2026-12-11 01:29:07

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeLogAnalysisAccessConfig](https://cloud.tencent.com/document/api/664/142211)
* [ModifyLogAnalysisStoreRegion](https://cloud.tencent.com/document/api/664/142210)

### 第 124 次发布

发布时间：2026-12-09 01:29:49

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyLogAnalysisCLSDeliveryDetail](https://cloud.tencent.com/document/api/664/142026)

新增数据结构：

* [LogAnalysisDeliveryCategory](https://cloud.tencent.com/document/api/664/90825#LogAnalysisDeliveryCategory)
* [LogAnalysisDeliveryRuleGroup](https://cloud.tencent.com/document/api/664/90825#LogAnalysisDeliveryRuleGroup)

### 第 123 次发布

发布时间：2026-12-08 01:52:04

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AlertInfo](https://cloud.tencent.com/document/api/664/90825#AlertInfo)

	* 新增成员：NameEn

* [CustomRiskRuleItem](https://cloud.tencent.com/document/api/664/90825#CustomRiskRuleItem)

	* 新增成员：SupportParams

* [TaskInfo](https://cloud.tencent.com/document/api/664/90825#TaskInfo)

	* 新增成员：SubTaskTotal, SubTaskFinished


### 第 122 次发布

发布时间：2026-12-03 01:29:26

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCWPSummary](https://cloud.tencent.com/document/api/664/141667)

新增数据结构：

* [CloudMachineInfo](https://cloud.tencent.com/document/api/664/90825#CloudMachineInfo)

### 第 121 次发布

发布时间：2026-12-02 01:28:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeEdrAlertCountForAsset](https://cloud.tencent.com/document/api/664/135947)

	* 新增入参：ResponseMode


修改数据结构：

* [AIAgentCredentialLocation](https://cloud.tencent.com/document/api/664/90825#AIAgentCredentialLocation)

	* 新增成员：InstanceName

* [HostAutoScaleConfig](https://cloud.tencent.com/document/api/664/90825#HostAutoScaleConfig)

	* 新增成员：Mode


### 第 120 次发布

发布时间：2026-11-30 20:58:58

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeCWPMachineApps](https://cloud.tencent.com/document/api/664/141581)
* [DescribeCWPMachineCoreModules](https://cloud.tencent.com/document/api/664/141580)
* [DescribeCWPMachineDatabases](https://cloud.tencent.com/document/api/664/141579)
* [DescribeCWPMachineEnvs](https://cloud.tencent.com/document/api/664/141578)
* [DescribeCWPMachineInitServices](https://cloud.tencent.com/document/api/664/141577)
* [DescribeCWPMachineJars](https://cloud.tencent.com/document/api/664/141576)
* [DescribeCWPMachinePlanTasks](https://cloud.tencent.com/document/api/664/141575)
* [DescribeCWPMachinePorts](https://cloud.tencent.com/document/api/664/141574)
* [DescribeCWPMachineProcess](https://cloud.tencent.com/document/api/664/141573)
* [DescribeCWPMachineSystemPkgs](https://cloud.tencent.com/document/api/664/141572)
* [DescribeCWPMachineSystems](https://cloud.tencent.com/document/api/664/141571)
* [DescribeCWPMachineUsers](https://cloud.tencent.com/document/api/664/141570)
* [DescribeCWPMachineVersionStatistics](https://cloud.tencent.com/document/api/664/141569)
* [DescribeCWPMachineWebApps](https://cloud.tencent.com/document/api/664/141568)
* [DescribeCWPMachineWebFrames](https://cloud.tencent.com/document/api/664/141567)
* [DescribeCWPMachineWebLocations](https://cloud.tencent.com/document/api/664/141566)
* [DescribeCWPMachineWebServices](https://cloud.tencent.com/document/api/664/141565)
* [DescribeVulFixRecommendList](https://cloud.tencent.com/document/api/664/141556)

修改接口：

* [ModifyEDRRule](https://cloud.tencent.com/document/api/664/133466)

	* 新增入参：ContainerEscapeRules, MemShellScanRule, RaspAllowRule, ContainerNodeInstanceIDsWithAppId, SuperNodeUniqueIDsWithAppId


新增数据结构：

* [MachineApp](https://cloud.tencent.com/document/api/664/90825#MachineApp)
* [MachineBaseInfo](https://cloud.tencent.com/document/api/664/90825#MachineBaseInfo)
* [MachineCoreModule](https://cloud.tencent.com/document/api/664/90825#MachineCoreModule)
* [MachineDatabase](https://cloud.tencent.com/document/api/664/90825#MachineDatabase)
* [MachineEnv](https://cloud.tencent.com/document/api/664/90825#MachineEnv)
* [MachineInitService](https://cloud.tencent.com/document/api/664/90825#MachineInitService)
* [MachineJar](https://cloud.tencent.com/document/api/664/90825#MachineJar)
* [MachinePlanTask](https://cloud.tencent.com/document/api/664/90825#MachinePlanTask)
* [MachinePort](https://cloud.tencent.com/document/api/664/90825#MachinePort)
* [MachineProcess](https://cloud.tencent.com/document/api/664/90825#MachineProcess)
* [MachineSystem](https://cloud.tencent.com/document/api/664/90825#MachineSystem)
* [MachineSystemPkg](https://cloud.tencent.com/document/api/664/90825#MachineSystemPkg)
* [MachineUser](https://cloud.tencent.com/document/api/664/90825#MachineUser)
* [MachineWebApp](https://cloud.tencent.com/document/api/664/90825#MachineWebApp)
* [MachineWebFrame](https://cloud.tencent.com/document/api/664/90825#MachineWebFrame)
* [MachineWebLocation](https://cloud.tencent.com/document/api/664/90825#MachineWebLocation)
* [MachineWebService](https://cloud.tencent.com/document/api/664/90825#MachineWebService)
* [RuleContentContainerEscape](https://cloud.tencent.com/document/api/664/90825#RuleContentContainerEscape)
* [RuleContentMemShellScan](https://cloud.tencent.com/document/api/664/90825#RuleContentMemShellScan)
* [RuleContentRaspAllow](https://cloud.tencent.com/document/api/664/90825#RuleContentRaspAllow)
* [SuperNodeWithAppIdItem](https://cloud.tencent.com/document/api/664/90825#SuperNodeWithAppIdItem)
* [VulFixRecommendItem](https://cloud.tencent.com/document/api/664/90825#VulFixRecommendItem)

修改数据结构：

* [ConditionMatch](https://cloud.tencent.com/document/api/664/90825#ConditionMatch)

	* 新增成员：NodeIDMatchString, NodeNameMatchString

* [EDRRule](https://cloud.tencent.com/document/api/664/90825#EDRRule)

	* 新增成员：ContainerEscapeRules, MemShellScanRule, RaspAllowRule, ContainerNodeInstanceIDs, SuperNodeUniqueIDs

* [EdrAlertDetail](https://cloud.tencent.com/document/api/664/90825#EdrAlertDetail)

	* 新增成员：RaspAttackType, MemshellTypeName




## 暴露面管理服务(ctem) 版本：2023-11-28

### 第 25 次发布

发布时间：2026-12-01 01:39:24

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DisplayApiSec](https://cloud.tencent.com/document/api/1755/120320#DisplayApiSec)

	* 新增成员：LastCheckTime




## 云服务器(cvm) 版本：2017-03-12

### 第 178 次发布

发布时间：2026-12-30 01:36:43

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Placement](https://cloud.tencent.com/document/api/213/15753#Placement)

	* 新增成员：PhysicalMachineIds


### 第 177 次发布

发布时间：2026-12-29 01:36:46

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [TerminateResourcePoolPacks](https://cloud.tencent.com/document/api/213/129949)

	* 新增入参：PhysicalMachineIds

	* <font color="#dd0000">**修改入参**：</font>DedicatedResourcePackIds


修改数据结构：

* [ResourcePoolPack](https://cloud.tencent.com/document/api/213/15753#ResourcePoolPack)

	* 新增成员：PhysicalMachineId


### 第 176 次发布

发布时间：2026-12-08 02:06:34

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeChcImportTask](https://cloud.tencent.com/document/api/213/141909)
* [ImportChcHosts](https://cloud.tencent.com/document/api/213/141908)

新增数据结构：

* [ChcImportResult](https://cloud.tencent.com/document/api/213/15753#ChcImportResult)
* [ImportChcHost](https://cloud.tencent.com/document/api/213/15753#ImportChcHost)



## 主机安全(cwp) 版本：2018-02-28

### 第 175 次发布

发布时间：2026-12-29 01:37:42

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeRaspAutoOpenConfig](https://cloud.tencent.com/document/api/296/143011)
* [ModifyRaspAutoOpenConfig](https://cloud.tencent.com/document/api/296/143010)

新增数据结构：

* [RaspAutoOpenProtectionConfig](https://cloud.tencent.com/document/api/296/19867#RaspAutoOpenProtectionConfig)

修改数据结构：

* [BashEventsInfoNew](https://cloud.tencent.com/document/api/296/19867#BashEventsInfoNew)

	* 新增成员：LargeCmd, LargeCmdDecoded


### 第 174 次发布

发布时间：2026-12-22 01:36:29

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateVulFix](https://cloud.tencent.com/document/api/296/99563)

	* 新增入参：SnapshotExceptionQuuids


### 第 173 次发布

发布时间：2026-12-02 01:36:04

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [BruteAttackInfo](https://cloud.tencent.com/document/api/296/19867#BruteAttackInfo)

	* 新增成员：MachineType

* [HostLoginList](https://cloud.tencent.com/document/api/296/19867#HostLoginList)

	* 新增成员：MachineType




## TDSQL-C MySQL 版(cynosdb) 版本：2019-01-07

### 第 209 次发布

发布时间：2026-12-31 01:40:45

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AIOptimizerTaskData](https://cloud.tencent.com/document/api/1003/48097#AIOptimizerTaskData)

	* 新增成员：TemplateId

* [CynosdbInstance](https://cloud.tencent.com/document/api/1003/48097#CynosdbInstance)

	* 新增成员：ServerlessGroupId

* [CynosdbInstanceDetail](https://cloud.tencent.com/document/api/1003/48097#CynosdbInstanceDetail)

	* 新增成员：ServerlessGroupId

* [ProxyGroup](https://cloud.tencent.com/document/api/1003/48097#ProxyGroup)

	* 新增成员：ServerlessGroupId


### 第 208 次发布

发布时间：2026-12-15 01:42:12

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifySSL](https://cloud.tencent.com/document/api/1003/142322)

### 第 207 次发布

发布时间：2026-12-08 02:17:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateClusters](https://cloud.tencent.com/document/api/1003/48087)

	* 新增入参：StorageVersion


### 第 206 次发布

发布时间：2026-12-03 01:41:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyClusterParam](https://cloud.tencent.com/document/api/1003/63365)

	* 新增出参：TaskId

* [ModifyInstanceParam](https://cloud.tencent.com/document/api/1003/92727)

	* 新增出参：TaskId

* [RollBackCluster](https://cloud.tencent.com/document/api/1003/70115)

	* 新增出参：TaskId


### 第 205 次发布

发布时间：2026-11-26 01:43:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateProxy](https://cloud.tencent.com/document/api/1003/94134)

	* 新增入参：ProxyVersion

* [DescribeSupportProxyVersion](https://cloud.tencent.com/document/api/1003/94260)

	* 新增入参：Zone, DbVersion, CynosVersion, StorageVersion

	* <font color="#dd0000">**修改入参**：</font>ClusterId

* [IsolateCluster](https://cloud.tencent.com/document/api/1003/48082)

	* 新增入参：ImmediateRecycleRo

* [IsolateInstance](https://cloud.tencent.com/document/api/1003/48081)

	* 新增入参：ImmediateRecycleRo


修改数据结构：

* [ProxyConfig](https://cloud.tencent.com/document/api/1003/48097#ProxyConfig)

	* 新增成员：ProxyVersion

* [UserHostPrivilege](https://cloud.tencent.com/document/api/1003/48097#UserHostPrivilege)

	* 新增成员：PrivilegeList




## 腾讯云数据分析智能体(dataagent) 版本：2025-05-13

### 第 27 次发布

发布时间：2026-12-17 01:52:28

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ChatAI](https://cloud.tencent.com/document/api/1800/125015)

	* 新增入参：ClientRequestId, Operation, QueueId, CommandId

* [StopChatAI](https://cloud.tencent.com/document/api/1800/125011)

	* 新增入参：ProjectId, RunId




## 大数据智能体工作台DataBuddy(databuddy) 版本：2026-07-15

### 第 36 次发布

发布时间：2026-12-29 01:43:36

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateScheduledTask](https://cloud.tencent.com/document/api/1835/141510)

	* 新增入参：TimeZone

* [DeleteView](https://cloud.tencent.com/document/api/1835/140009)

	* 新增入参：ConnectionId, CatalogSource

* [GetView](https://cloud.tencent.com/document/api/1835/140006)

	* 新增入参：ConnectionId, CatalogSource

* [UpdateScheduledTask](https://cloud.tencent.com/document/api/1835/141503)

	* 新增入参：TimeZone, Tags

* [UpdateView](https://cloud.tencent.com/document/api/1835/139991)

	* 新增入参：ConnectionId, CatalogSource


修改数据结构：

* [ScheduledTaskDetail](https://cloud.tencent.com/document/api/1835/138006#ScheduledTaskDetail)

	* 新增成员：TimeZone

* [WorkspaceUserInfo](https://cloud.tencent.com/document/api/1835/138006#WorkspaceUserInfo)

	* 新增成员：PhoneNum, Email


### 第 35 次发布

发布时间：2026-12-28 01:43:47

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141504)

	* 新增入参：ModelPolicyPatch


新增数据结构：

* [AnalysisAgentModelChange](https://cloud.tencent.com/document/api/1835/138006#AnalysisAgentModelChange)
* [AnalysisAgentModelPolicyPatch](https://cloud.tencent.com/document/api/1835/138006#AnalysisAgentModelPolicyPatch)

修改数据结构：

* [UpdateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateAnalysisSpaceRsp)

	* 新增成员：PolicyRevision


### 第 34 次发布

发布时间：2026-12-24 01:48:18

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [GetWorkflowTaskRunRsp](https://cloud.tencent.com/document/api/1835/138006#GetWorkflowTaskRunRsp)

	* 新增成员：OutputParams

* [WorkflowTaskRun](https://cloud.tencent.com/document/api/1835/138006#WorkflowTaskRun)

	* 新增成员：OutputParams


### 第 33 次发布

发布时间：2026-12-23 01:45:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateScheduledTask](https://cloud.tencent.com/document/api/1835/141510)

	* 新增入参：Timezone, AlarmEnabled, AlarmChannels, Prompts, Tags

	* <font color="#dd0000">**修改入参**：</font>Prompt

* [UpdateScheduledTask](https://cloud.tencent.com/document/api/1835/141503)

	* 新增入参：Timezone, AlarmEnabled, AlarmChannels, Prompts, AnalysisSpaceId


新增数据结构：

* [ScheduledTaskPromptBlock](https://cloud.tencent.com/document/api/1835/138006#ScheduledTaskPromptBlock)

修改数据结构：

* [ListLocationsRsp](https://cloud.tencent.com/document/api/1835/138006#ListLocationsRsp)

	* 新增成员：PageNumber, PageSize

* [ScheduledTaskDetail](https://cloud.tencent.com/document/api/1835/138006#ScheduledTaskDetail)

	* 新增成员：Timezone, AlarmEnabled, AlarmChannels, Prompts, Tags


### 第 32 次发布

发布时间：2026-12-22 01:42:38

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ListSemanticModels](https://cloud.tencent.com/document/api/1835/141627)


### 第 31 次发布

发布时间：2026-12-21 01:43:17

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateSemanticModel](https://cloud.tencent.com/document/api/1835/142499)
* [UpdateSemanticModel](https://cloud.tencent.com/document/api/1835/142498)

### 第 30 次发布

发布时间：2026-12-18 01:42:48

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateCompute](https://cloud.tencent.com/document/api/1835/142433)
* [GetCompute](https://cloud.tencent.com/document/api/1835/142432)
* [UpdateCompute](https://cloud.tencent.com/document/api/1835/142431)

新增数据结构：

* [ComputeAccessInfo](https://cloud.tencent.com/document/api/1835/138006#ComputeAccessInfo)
* [ComputeBasicInfo](https://cloud.tencent.com/document/api/1835/138006#ComputeBasicInfo)
* [ComputeConfig](https://cloud.tencent.com/document/api/1835/138006#ComputeConfig)
* [CreateComputeRsp](https://cloud.tencent.com/document/api/1835/138006#CreateComputeRsp)
* [GetComputeRsp](https://cloud.tencent.com/document/api/1835/138006#GetComputeRsp)
* [PayInfoOpenAPI](https://cloud.tencent.com/document/api/1835/138006#PayInfoOpenAPI)
* [UpdateComputeRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateComputeRsp)

修改数据结构：

* [NameIdentifier](https://cloud.tencent.com/document/api/1835/138006#NameIdentifier)

	* 新增成员：ConnectionType


### 第 29 次发布

发布时间：2026-12-17 01:52:47

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TagItem](https://cloud.tencent.com/document/api/1835/138006#TagItem)

	* 新增成员：IsDeleted, DeletedBy, DeletedTime


### 第 28 次发布

发布时间：2026-12-16 01:52:07

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [GetAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#GetAnalysisSpaceRsp)

	* 新增成员：Health, PrepareStatus, PrepareError, ReportStyle


### 第 27 次发布

发布时间：2026-12-15 01:44:30

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddConsoleUsers](https://cloud.tencent.com/document/api/1835/138510)

	* 新增入参：UserNames, CamRoleId

	* <font color="#dd0000">**修改入参**：</font>UserUins

* [ListTags](https://cloud.tencent.com/document/api/1835/141497)

	* <font color="#dd0000">**删除入参**：</font>KeyWord


### 第 26 次发布

发布时间：2026-12-14 01:42:48

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [GetQueryRunRsp](https://cloud.tencent.com/document/api/1835/138006#GetQueryRunRsp)

	* <font color="#dd0000">**删除成员**：</font>DashBoardConf


### 第 25 次发布

发布时间：2026-12-11 01:43:26

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ListTags](https://cloud.tencent.com/document/api/1835/141497)

	* 新增入参：Keyword


### 第 24 次发布

发布时间：2026-12-10 17:14:42

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DeleteCompute](https://cloud.tencent.com/document/api/1835/141478)

	* <font color="#dd0000">**删除入参**：</font>ResourceId

* [StartCompute](https://cloud.tencent.com/document/api/1835/139018)

	* <font color="#dd0000">**删除入参**：</font>ResourceId

* [StopCompute](https://cloud.tencent.com/document/api/1835/139017)

	* <font color="#dd0000">**删除入参**：</font>ResourceId


修改数据结构：

* [AnalysisSpaceListItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceListItem)

	* 新增成员：KbId

* [GetQueryRunRsp](https://cloud.tencent.com/document/api/1835/138006#GetQueryRunRsp)

	* 新增成员：DashboardConf


### 第 23 次发布

发布时间：2026-12-08 02:22:20

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ListSemanticModels](https://cloud.tencent.com/document/api/1835/141627)

	* 新增入参：Keyword, OrderBys


修改数据结构：

* [ListSemanticModelsRsp](https://cloud.tencent.com/document/api/1835/138006#ListSemanticModelsRsp)

	* 新增成员：Items


### 第 22 次发布

发布时间：2026-12-02 01:43:31

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteSemanticModel](https://cloud.tencent.com/document/api/1835/141632)
* [DisableSemanticModel](https://cloud.tencent.com/document/api/1835/141631)
* [EnableSemanticModel](https://cloud.tencent.com/document/api/1835/141630)
* [ExportSemanticModel](https://cloud.tencent.com/document/api/1835/141629)
* [GetSemanticModel](https://cloud.tencent.com/document/api/1835/141628)
* [ListSemanticModels](https://cloud.tencent.com/document/api/1835/141627)

新增数据结构：

* [ColVO](https://cloud.tencent.com/document/api/1835/138006#ColVO)
* [DictItemVO](https://cloud.tencent.com/document/api/1835/138006#DictItemVO)
* [DimensionSourceVO](https://cloud.tencent.com/document/api/1835/138006#DimensionSourceVO)
* [DimensionTypeParamVO](https://cloud.tencent.com/document/api/1835/138006#DimensionTypeParamVO)
* [EdgeRelationVO](https://cloud.tencent.com/document/api/1835/138006#EdgeRelationVO)
* [EdgeVO](https://cloud.tencent.com/document/api/1835/138006#EdgeVO)
* [ExportYamlRsp](https://cloud.tencent.com/document/api/1835/138006#ExportYamlRsp)
* [ExpressionVO](https://cloud.tencent.com/document/api/1835/138006#ExpressionVO)
* [GetSemanticModelRsp](https://cloud.tencent.com/document/api/1835/138006#GetSemanticModelRsp)
* [ListSemanticModelsRsp](https://cloud.tencent.com/document/api/1835/138006#ListSemanticModelsRsp)
* [NodeDataVO](https://cloud.tencent.com/document/api/1835/138006#NodeDataVO)
* [NodeTreeVO](https://cloud.tencent.com/document/api/1835/138006#NodeTreeVO)
* [NodeVO](https://cloud.tencent.com/document/api/1835/138006#NodeVO)
* [OffsetWindowVO](https://cloud.tencent.com/document/api/1835/138006#OffsetWindowVO)
* [SemanticModelVO](https://cloud.tencent.com/document/api/1835/138006#SemanticModelVO)
* [SemanticSkippedOfflineItem](https://cloud.tencent.com/document/api/1835/138006#SemanticSkippedOfflineItem)
* [SimpleDimensionVO](https://cloud.tencent.com/document/api/1835/138006#SimpleDimensionVO)
* [SimpleLogicalViewVO](https://cloud.tencent.com/document/api/1835/138006#SimpleLogicalViewVO)
* [SimpleMetricVO](https://cloud.tencent.com/document/api/1835/138006#SimpleMetricVO)
* [SourceVO](https://cloud.tencent.com/document/api/1835/138006#SourceVO)
* [TagRefVO](https://cloud.tencent.com/document/api/1835/138006#TagRefVO)
* [YamlDetail](https://cloud.tencent.com/document/api/1835/138006#YamlDetail)
* [YamlOpRsp](https://cloud.tencent.com/document/api/1835/138006#YamlOpRsp)
* [YamlSummary](https://cloud.tencent.com/document/api/1835/138006#YamlSummary)

### 第 21 次发布

发布时间：2026-12-01 01:48:29

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141511)

	* 新增入参：AsyncPrepare, ReportStyle

* [UpdateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141504)

	* 新增入参：ReportStyle


新增数据结构：

* [AnalysisAgentHealth](https://cloud.tencent.com/document/api/1835/138006#AnalysisAgentHealth)

修改数据结构：

* [AnalysisSpaceListItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceListItem)

	* 新增成员：Health, PrepareStatus, PrepareError

* [CreateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#CreateAnalysisSpaceRsp)

	* 新增成员：PrepareStatus


### 第 20 次发布

发布时间：2026-11-30 02:18:50

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BatchAttachAssetTag](https://cloud.tencent.com/document/api/1835/141502)
* [CreateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141511)
* [CreateQuery](https://cloud.tencent.com/document/api/1835/141488)
* [CreateScheduledTask](https://cloud.tencent.com/document/api/1835/141510)
* [CreateTags](https://cloud.tencent.com/document/api/1835/141501)
* [DeleteAnalysisSpace](https://cloud.tencent.com/document/api/1835/141509)
* [DeleteCompute](https://cloud.tencent.com/document/api/1835/141478)
* [DeleteQuery](https://cloud.tencent.com/document/api/1835/141487)
* [DeleteScheduledTask](https://cloud.tencent.com/document/api/1835/141508)
* [DeleteTags](https://cloud.tencent.com/document/api/1835/141500)
* [GetAnalysisSpace](https://cloud.tencent.com/document/api/1835/141507)
* [GetAssetTags](https://cloud.tencent.com/document/api/1835/141499)
* [GetQuery](https://cloud.tencent.com/document/api/1835/141486)
* [GetQueryRun](https://cloud.tencent.com/document/api/1835/141485)
* [GetTags](https://cloud.tencent.com/document/api/1835/141498)
* [GrantEntityPermission](https://cloud.tencent.com/document/api/1835/141495)
* [ListAnalysisSpaces](https://cloud.tencent.com/document/api/1835/141506)
* [ListEntityPermissionScopes](https://cloud.tencent.com/document/api/1835/141494)
* [ListEntityPermissions](https://cloud.tencent.com/document/api/1835/141493)
* [ListEntityTypeMetas](https://cloud.tencent.com/document/api/1835/141492)
* [ListQueries](https://cloud.tencent.com/document/api/1835/141484)
* [ListQueryRuns](https://cloud.tencent.com/document/api/1835/141483)
* [ListReleasedQueries](https://cloud.tencent.com/document/api/1835/141482)
* [ListScheduledTaskLogs](https://cloud.tencent.com/document/api/1835/141505)
* [ListTags](https://cloud.tencent.com/document/api/1835/141497)
* [PublishQuery](https://cloud.tencent.com/document/api/1835/141481)
* [RevokeEntityPermission](https://cloud.tencent.com/document/api/1835/141491)
* [UpdateAnalysisSpace](https://cloud.tencent.com/document/api/1835/141504)
* [UpdateEntityPermission](https://cloud.tencent.com/document/api/1835/141490)
* [UpdateQuery](https://cloud.tencent.com/document/api/1835/141480)
* [UpdateScheduledTask](https://cloud.tencent.com/document/api/1835/141503)
* [UpdateTags](https://cloud.tencent.com/document/api/1835/141496)

修改接口：

* [CreateCatalog](https://cloud.tencent.com/document/api/1835/139028)

	* 新增入参：AutoCollectConfig


新增数据结构：

* [AnalysisSpaceListItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceListItem)
* [AnalysisSpacePermissionInfo](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpacePermissionInfo)
* [AnalysisSpaceResourceItem](https://cloud.tencent.com/document/api/1835/138006#AnalysisSpaceResourceItem)
* [AssetFieldTagInfo](https://cloud.tencent.com/document/api/1835/138006#AssetFieldTagInfo)
* [AssetItem](https://cloud.tencent.com/document/api/1835/138006#AssetItem)
* [AssetTagInfo](https://cloud.tencent.com/document/api/1835/138006#AssetTagInfo)
* [AssetTagsResult](https://cloud.tencent.com/document/api/1835/138006#AssetTagsResult)
* [AttachAssetTagItem](https://cloud.tencent.com/document/api/1835/138006#AttachAssetTagItem)
* [AttachAssetTagResult](https://cloud.tencent.com/document/api/1835/138006#AttachAssetTagResult)
* [AttachTagInfo](https://cloud.tencent.com/document/api/1835/138006#AttachTagInfo)
* [BatchAttachAssetTagRsp](https://cloud.tencent.com/document/api/1835/138006#BatchAttachAssetTagRsp)
* [CatalogAutoCollectConfig](https://cloud.tencent.com/document/api/1835/138006#CatalogAutoCollectConfig)
* [CreateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#CreateAnalysisSpaceRsp)
* [CreateScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#CreateScheduledTaskRsp)
* [CreateTagInfo](https://cloud.tencent.com/document/api/1835/138006#CreateTagInfo)
* [CreateTagResultItem](https://cloud.tencent.com/document/api/1835/138006#CreateTagResultItem)
* [CreateTagValueInfo](https://cloud.tencent.com/document/api/1835/138006#CreateTagValueInfo)
* [CreateTagValueResultItem](https://cloud.tencent.com/document/api/1835/138006#CreateTagValueResultItem)
* [CreateTagsRsp](https://cloud.tencent.com/document/api/1835/138006#CreateTagsRsp)
* [DeleteAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteAnalysisSpaceRsp)
* [DeleteComputeRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteComputeRsp)
* [DeleteQueryRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteQueryRsp)
* [DeleteScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteScheduledTaskRsp)
* [DeleteTagsRsp](https://cloud.tencent.com/document/api/1835/138006#DeleteTagsRsp)
* [EntityTypeMeta](https://cloud.tencent.com/document/api/1835/138006#EntityTypeMeta)
* [GetAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#GetAnalysisSpaceRsp)
* [GetAssetTagsRsp](https://cloud.tencent.com/document/api/1835/138006#GetAssetTagsRsp)
* [GetQueryRunRsp](https://cloud.tencent.com/document/api/1835/138006#GetQueryRunRsp)
* [GetTagsRsp](https://cloud.tencent.com/document/api/1835/138006#GetTagsRsp)
* [GrantEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#GrantEntityPermissionRsp)
* [ListAnalysisSpacesRsp](https://cloud.tencent.com/document/api/1835/138006#ListAnalysisSpacesRsp)
* [ListEntityPermissionScopesRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityPermissionScopesRsp)
* [ListEntityPermissionsRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityPermissionsRsp)
* [ListEntityTypeMetasRsp](https://cloud.tencent.com/document/api/1835/138006#ListEntityTypeMetasRsp)
* [ListQueriesRsp](https://cloud.tencent.com/document/api/1835/138006#ListQueriesRsp)
* [ListQueryRunsRsp](https://cloud.tencent.com/document/api/1835/138006#ListQueryRunsRsp)
* [ListReleasedQueriesRsp](https://cloud.tencent.com/document/api/1835/138006#ListReleasedQueriesRsp)
* [ListTagsRsp](https://cloud.tencent.com/document/api/1835/138006#ListTagsRsp)
* [MetaCollectTriggerConfig](https://cloud.tencent.com/document/api/1835/138006#MetaCollectTriggerConfig)
* [PermissionFailItem](https://cloud.tencent.com/document/api/1835/138006#PermissionFailItem)
* [PermissionGrant](https://cloud.tencent.com/document/api/1835/138006#PermissionGrant)
* [PermissionGrantItem](https://cloud.tencent.com/document/api/1835/138006#PermissionGrantItem)
* [PublishQueryRsp](https://cloud.tencent.com/document/api/1835/138006#PublishQueryRsp)
* [QueryBrief](https://cloud.tencent.com/document/api/1835/138006#QueryBrief)
* [QueryConfig](https://cloud.tencent.com/document/api/1835/138006#QueryConfig)
* [QueryResultColumn](https://cloud.tencent.com/document/api/1835/138006#QueryResultColumn)
* [QueryRsp](https://cloud.tencent.com/document/api/1835/138006#QueryRsp)
* [QueryRun](https://cloud.tencent.com/document/api/1835/138006#QueryRun)
* [QueryRunExecution](https://cloud.tencent.com/document/api/1835/138006#QueryRunExecution)
* [QueryStorage](https://cloud.tencent.com/document/api/1835/138006#QueryStorage)
* [ReleasedQuery](https://cloud.tencent.com/document/api/1835/138006#ReleasedQuery)
* [RevokeEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#RevokeEntityPermissionRsp)
* [ScheduledTaskFile](https://cloud.tencent.com/document/api/1835/138006#ScheduledTaskFile)
* [TagIdRelation](https://cloud.tencent.com/document/api/1835/138006#TagIdRelation)
* [TagInfoResult](https://cloud.tencent.com/document/api/1835/138006#TagInfoResult)
* [TagItem](https://cloud.tencent.com/document/api/1835/138006#TagItem)
* [TagMaskPolicyBrief](https://cloud.tencent.com/document/api/1835/138006#TagMaskPolicyBrief)
* [TagValueItem](https://cloud.tencent.com/document/api/1835/138006#TagValueItem)
* [TagValueQueryItem](https://cloud.tencent.com/document/api/1835/138006#TagValueQueryItem)
* [TagValueResultItem](https://cloud.tencent.com/document/api/1835/138006#TagValueResultItem)
* [UpdateAnalysisSpaceRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateAnalysisSpaceRsp)
* [UpdateEntityPermissionRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateEntityPermissionRsp)
* [UpdatePolicyAttaching](https://cloud.tencent.com/document/api/1835/138006#UpdatePolicyAttaching)
* [UpdateScheduledTaskRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateScheduledTaskRsp)
* [UpdateSecurityTypes](https://cloud.tencent.com/document/api/1835/138006#UpdateSecurityTypes)
* [UpdateTagInfo](https://cloud.tencent.com/document/api/1835/138006#UpdateTagInfo)
* [UpdateTagValueInfo](https://cloud.tencent.com/document/api/1835/138006#UpdateTagValueInfo)
* [UpdateTagsRsp](https://cloud.tencent.com/document/api/1835/138006#UpdateTagsRsp)

修改数据结构：

* [CreateCatalogRsp](https://cloud.tencent.com/document/api/1835/138006#CreateCatalogRsp)

	* 新增成员：MetaCollectTaskConfigured




## 数据库智能管家 DBbrain(dbbrain) 版本：2021-05-27

### 第 73 次发布

发布时间：2026-12-16 01:53:58

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeProcessListV2](https://cloud.tencent.com/document/api/1130/142363)

修改接口：

* [DescribeTopSpaceSchemasV2](https://cloud.tencent.com/document/api/1130/140188)

	* 新增出参：SqlServerObjects

* [DescribeTopSpaceTablesV2](https://cloud.tencent.com/document/api/1130/138545)

	* 新增出参：SqlServerObjects


新增数据结构：

* [DescribeProcessListMongodbParams](https://cloud.tencent.com/document/api/1130/57812#DescribeProcessListMongodbParams)
* [DescribeProcessListMysqlParams](https://cloud.tencent.com/document/api/1130/57812#DescribeProcessListMysqlParams)
* [DescribeProcessListPostgresParams](https://cloud.tencent.com/document/api/1130/57812#DescribeProcessListPostgresParams)
* [DescribeProcessListRedisParams](https://cloud.tencent.com/document/api/1130/57812#DescribeProcessListRedisParams)
* [DescribeProcessListSqlServerParams](https://cloud.tencent.com/document/api/1130/57812#DescribeProcessListSqlServerParams)
* [MongodbProcessResult](https://cloud.tencent.com/document/api/1130/57812#MongodbProcessResult)
* [MySqlProcessItem](https://cloud.tencent.com/document/api/1130/57812#MySqlProcessItem)
* [MysqlProcessResult](https://cloud.tencent.com/document/api/1130/57812#MysqlProcessResult)
* [NodeStatItem](https://cloud.tencent.com/document/api/1130/57812#NodeStatItem)
* [PostgresProcessItem](https://cloud.tencent.com/document/api/1130/57812#PostgresProcessItem)
* [PostgresProcessList](https://cloud.tencent.com/document/api/1130/57812#PostgresProcessList)
* [PostgresProcessResult](https://cloud.tencent.com/document/api/1130/57812#PostgresProcessResult)
* [ProcessStatisticInfo](https://cloud.tencent.com/document/api/1130/57812#ProcessStatisticInfo)
* [ProcessStatistics](https://cloud.tencent.com/document/api/1130/57812#ProcessStatistics)
* [RedisProcessItem](https://cloud.tencent.com/document/api/1130/57812#RedisProcessItem)
* [RedisProcessResult](https://cloud.tencent.com/document/api/1130/57812#RedisProcessResult)
* [SqlServerProcessItem](https://cloud.tencent.com/document/api/1130/57812#SqlServerProcessItem)
* [SqlServerProcessList](https://cloud.tencent.com/document/api/1130/57812#SqlServerProcessList)
* [SqlServerProcessResult](https://cloud.tencent.com/document/api/1130/57812#SqlServerProcessResult)
* [SqlTplStatItem](https://cloud.tencent.com/document/api/1130/57812#SqlTplStatItem)
* [StatItem](https://cloud.tencent.com/document/api/1130/57812#StatItem)

修改数据结构：

* [SqlServerSpaceObjectItem](https://cloud.tencent.com/document/api/1130/57812#SqlServerSpaceObjectItem)

	* 新增成员：LogLength


### 第 72 次发布

发布时间：2026-12-03 01:44:59

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateTableSpaceDataRefreshTaskV2](https://cloud.tencent.com/document/api/1130/141669)
* [DescribeTableSpaceDataRefreshTasksV2](https://cloud.tencent.com/document/api/1130/141668)

新增数据结构：

* [TableSpaceDataRefreshTasksTaskInfo](https://cloud.tencent.com/document/api/1130/57812#TableSpaceDataRefreshTasksTaskInfo)



## 数据库智能管家 DBbrain(dbbrain) 版本：2019-10-16



## 云数据库独享集群(dbdc) 版本：2020-10-29

### 第 20 次发布

发布时间：2026-12-28 01:46:19

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddDBCustomClusterContainerSubnets](https://cloud.tencent.com/document/api/1322/142891)
* [DescribeDBCustomAddons](https://cloud.tencent.com/document/api/1322/142896)
* [DescribeDBCustomClusterAddonConfig](https://cloud.tencent.com/document/api/1322/142895)
* [DescribeDBCustomClusterAddons](https://cloud.tencent.com/document/api/1322/142894)
* [ModifyDBCustomClusterAddon](https://cloud.tencent.com/document/api/1322/142893)

修改接口：

* [CreateDBCustomCluster](https://cloud.tencent.com/document/api/1322/132930)

	* 新增入参：Addons


新增数据结构：

* [DBCustomAddon](https://cloud.tencent.com/document/api/1322/74754#DBCustomAddon)
* [DBCustomAddonSpec](https://cloud.tencent.com/document/api/1322/74754#DBCustomAddonSpec)
* [DBCustomClusterAddon](https://cloud.tencent.com/document/api/1322/74754#DBCustomClusterAddon)

修改数据结构：

* [DBCustomNode](https://cloud.tencent.com/document/api/1322/74754#DBCustomNode)

	* 新增成员：ImageType


### 第 19 次发布

发布时间：2026-12-14 01:45:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateDBCustomNodes](https://cloud.tencent.com/document/api/1322/132929)

	* 新增入参：UserData




## 数据湖计算 DLC(dlc) 版本：2021-01-25

### 第 197 次发布

发布时间：2026-12-30 01:47:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateApiKey](https://cloud.tencent.com/document/api/1342/137422)

	* 新增入参：Scope

	* 新增出参：Scope


### 第 196 次发布

发布时间：2026-12-25 01:49:12

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateApiKey](https://cloud.tencent.com/document/api/1342/137422)

	* 新增入参：WorkloadId, PublicKey

	* 新增出参：WorkloadId, ExpiresAt, TunnelUrl, HostKey, User, DashboardUrl


### 第 195 次发布

发布时间：2026-12-18 01:46:49

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [UserInfo](https://cloud.tencent.com/document/api/1342/53778#UserInfo)

	* 新增成员：PolicySetLength, WorkGroupSetLength


### 第 194 次发布

发布时间：2026-12-15 01:48:34

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DataEngineInfo](https://cloud.tencent.com/document/api/1342/53778#DataEngineInfo)

	* 新增成员：EngineTenantType, SupportTccMultiTenant

* [DatasourceConnectionInfo](https://cloud.tencent.com/document/api/1342/53778#DatasourceConnectionInfo)

	* 新增成员：CatalogTenantType, SupportTccMultiTenant


### 第 193 次发布

发布时间：2026-12-11 01:47:27

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInferenceService](https://cloud.tencent.com/document/api/1342/135625)

	* 新增入参：AutoCreateApiKey

* [ListApiKeys](https://cloud.tencent.com/document/api/1342/137420)

	* 新增入参：ServiceId


### 第 192 次发布

发布时间：2026-12-07 01:54:45

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePartitionQueue](https://cloud.tencent.com/document/api/1342/135517)

	* 新增入参：HybridElasticEnabled, MaxElasticCu

* [ModifyPartitionQueue](https://cloud.tencent.com/document/api/1342/135507)

	* 新增入参：MaxElasticCu, HybridElasticEnabled


修改数据结构：

* [PartitionInfo](https://cloud.tencent.com/document/api/1342/53778#PartitionInfo)

	* 新增成员：IsolatedTime

* [QueueInfo](https://cloud.tencent.com/document/api/1342/53778#QueueInfo)

	* 新增成员：HybridElasticStatus, MaxElasticCu


### 第 191 次发布

发布时间：2026-12-04 01:46:30

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateJob](https://cloud.tencent.com/document/api/1342/138819)

	* 新增入参：JobSource, SourceExtra

* [CreateJobDefinition](https://cloud.tencent.com/document/api/1342/138818)

	* 新增入参：JobSource, SourceExtra

* [CreateJobFromDefinition](https://cloud.tencent.com/document/api/1342/138817)

	* 新增入参：JobSource, SourceExtra

* [DescribeForbiddenTablePro](https://cloud.tencent.com/document/api/1342/88102)

	* 新增出参：ForbiddenTableProperties

* [ModifyJobDefinition](https://cloud.tencent.com/document/api/1342/138810)

	* 新增入参：JobSource, SourceExtra


修改数据结构：

* [TableBaseInfo](https://cloud.tencent.com/document/api/1342/53778#TableBaseInfo)




## DNSPod(dnspod) 版本：2021-03-23

### 第 55 次发布

发布时间：2026-12-02 01:51:05

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateSubdomainValidateTXTValue](https://cloud.tencent.com/document/api/1427/113012)

	* 新增出参：ExpireTime




## 数据安全治理中心(dsgc) 版本：2019-07-23

### 第 36 次发布

发布时间：2026-11-24 02:00:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDSPACategories](https://cloud.tencent.com/document/api/1087/97224)

	* 新增入参：Filters, Keyword




## 数据传输服务(dts) 版本：2021-12-06

### 第 67 次发布

发布时间：2026-12-31 01:52:25

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifySyncEndpointInfos](https://cloud.tencent.com/document/api/571/143136)

### 第 66 次发布

发布时间：2026-12-29 01:53:11

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ConfigureSubscribeJob](https://cloud.tencent.com/document/api/571/102952)

	* 新增入参：ConsumerSecurityGroupIds

* [DescribeSubscribeDetail](https://cloud.tencent.com/document/api/571/102944)

	* 新增出参：ConsumerSecurityGroupIds


修改数据结构：

* [DetailCheckItem](https://cloud.tencent.com/document/api/571/82108#DetailCheckItem)

	* 新增成员：CheckItemId, CheckItemType, Skippable

* [IncCompareAbstractInfo](https://cloud.tencent.com/document/api/571/82108#IncCompareAbstractInfo)

	* 新增成员：StartPositionTime, CurrentPositionTime, UnavailableRecord

* [ProcessStepTip](https://cloud.tencent.com/document/api/571/82108#ProcessStepTip)

	* 新增成员：CheckItemId, CheckItemName, CheckItemType, Status, Skippable


### 第 65 次发布

发布时间：2026-12-16 02:03:51

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [CompareKeyValuePairOpt](https://cloud.tencent.com/document/api/571/82108#CompareKeyValuePairOpt)

修改数据结构：

* [CompareObject](https://cloud.tencent.com/document/api/571/82108#CompareObject)

	* 新增成员：ExtraAttr


### 第 64 次发布

发布时间：2026-12-08 02:43:59

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeMigrateAccountList](https://cloud.tencent.com/document/api/571/141910)

修改接口：

* [ConfigureSyncJob](https://cloud.tencent.com/document/api/571/82107)

	* 新增入参：ReverseOptions, SyncTopology

* [CreateMigrationService](https://cloud.tencent.com/document/api/571/82091)

	* 新增入参：PurchaseMode, SrcShardCount

	* <font color="#dd0000">**修改入参**：</font>InstanceClass

* [CreateSubscribe](https://cloud.tencent.com/document/api/571/102950)

	* 新增入参：PurchaseMode, SrcShardCount

	* <font color="#dd0000">**修改入参**：</font>PayType

* [CreateSyncJob](https://cloud.tencent.com/document/api/571/82105)

	* 新增入参：SyncTopology, PurchaseMode, SrcShardCount

	* <font color="#dd0000">**修改入参**：</font>PayMode

* [DescribeCompareDiffItems](https://cloud.tencent.com/document/api/571/130618)

	* 新增出参：FullCount, DownloadUrl

* [DescribeMigrationDetail](https://cloud.tencent.com/document/api/571/82085)

	* 新增出参：SrcShardCount, BilledShardCount, PurchaseMode, PendingPaymentExpireTime, HasUnpaidOrder

* [DescribeSubscribeDetail](https://cloud.tencent.com/document/api/571/102944)

	* 新增出参：SrcShardCount, BilledShardCount, NextBilledShardCount, NextBilledShardTime, PurchaseMode, PendingPaymentExpireTime, HasUnpaidOrder

* [DescribeSyncCompareDiffItems](https://cloud.tencent.com/document/api/571/130619)

	* 新增出参：DownloadUrl, FullCount


新增数据结构：

* [AccountOption](https://cloud.tencent.com/document/api/571/82108#AccountOption)
* [SourceAccountItem](https://cloud.tencent.com/document/api/571/82108#SourceAccountItem)

修改数据结构：

* [CompareDetailInfo](https://cloud.tencent.com/document/api/571/82108#CompareDetailInfo)

	* 新增成员：InFlight

* [JobItem](https://cloud.tencent.com/document/api/571/82108#JobItem)

	* 新增成员：SrcShardCount, BilledShardCount, PurchaseMode, PendingPaymentExpireTime, HasUnpaidOrder

* [MigrateOption](https://cloud.tencent.com/document/api/571/82108#MigrateOption)

	* 新增成员：AccountList

* [SubscribeCheckStepTip](https://cloud.tencent.com/document/api/571/82108#SubscribeCheckStepTip)

	* 新增成员：Code, Solution

* [SubscribeInfo](https://cloud.tencent.com/document/api/571/82108#SubscribeInfo)

	* 新增成员：SrcShardCount, BilledShardCount, NextBilledShardCount, NextBilledShardTime, PurchaseMode, PendingPaymentExpireTime, HasUnpaidOrder

* [SyncDetailInfo](https://cloud.tencent.com/document/api/571/82108#SyncDetailInfo)

	* 新增成员：CauseOfSwapDisable

* [SyncJobInfo](https://cloud.tencent.com/document/api/571/82108#SyncJobInfo)

	* 新增成员：SyncTopology, GroupId, GroupMembers, GroupMemberType, SrcShardCount, BilledShardCount, NextBilledShardCount, NextBilledShardTime, PurchaseMode, PendingPaymentExpireTime, HasUnpaidOrder




## 数据传输服务(dts) 版本：2018-03-30



## 事件总线(eb) 版本：2021-04-16

### 第 19 次发布

发布时间：2026-12-25 01:55:37

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [PutEvents](https://cloud.tencent.com/document/api/1359/68465)

	* 新增出参：EventList


新增数据结构：

* [PutEventsRespEventList](https://cloud.tencent.com/document/api/1359/67704#PutEventsRespEventList)



## 英文作文批改(ecc) 版本：2018-12-13

### 第 5 次发布

发布时间：2026-12-04 01:53:43

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**预下线接口**：</font>

* CorrectMultiImage
* DescribeTask
* ECC
* EHOCR



## 边缘可用区(edgezone) 版本：2026-04-01

### 第 3 次发布

发布时间：2026-12-23 01:57:39

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePublicNetworkInstance](https://cloud.tencent.com/document/api/1379/138322)

	* 新增入参：OspfAreaId, OspfHelloInterval, OspfMd5Password

* [ModifyPublicNetworkInstance](https://cloud.tencent.com/document/api/1379/138367)

	* 新增入参：Bandwidth, BgpAsNumber, BgpPassword, OspfAreaId, OspfHelloInterval

	* <font color="#dd0000">**修改入参**：</font>NetworkInstanceName


新增数据结构：

* [BgpNeighborAddress](https://cloud.tencent.com/document/api/1379/138331#BgpNeighborAddress)

修改数据结构：

* [PublicNetworkInstanceInfo](https://cloud.tencent.com/document/api/1379/138331#PublicNetworkInstanceInfo)

	* 新增成员：BgpAsNumber, BgpPassword, InstanceType, TencentSideAs, TenantSideAs, NeighborRemoteAs, BgpNeighborAddress, AppId, OspfAreaId, OspfHelloInterval, OspfDeadInterval, OspfMd5Password, OspfRouterId

* [PublicNetworkSegment](https://cloud.tencent.com/document/api/1379/138331#PublicNetworkSegment)

	* 新增成员：VlanId




## 弹性 MapReduce(emr) 版本：2019-01-03

### 第 170 次发布

发布时间：2026-12-30 01:56:28

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCloudInstance](https://cloud.tencent.com/document/api/589/113701)

	* 新增入参：TCLakeApplicationRole, PrometheusInstanceId, MetricsCollectionServices, LogCollectionServices


修改数据结构：

* [AirflowGitCredentialInput](https://cloud.tencent.com/document/api/589/33981#AirflowGitCredentialInput)


### 第 169 次发布

发布时间：2026-12-29 01:55:37

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [InstallSoftware](https://cloud.tencent.com/document/api/589/130892)

	* 新增入参：LogCollectionServices, MetricsCollectionServices, PrometheusInstanceId, LogStoreID

	* <font color="#dd0000">**修改入参**：</font>SoftInfo


新增数据结构：

* [ExistingPVCVolume](https://cloud.tencent.com/document/api/589/33981#ExistingPVCVolume)

修改数据结构：

* [DynamicInstanceForm](https://cloud.tencent.com/document/api/589/33981#DynamicInstanceForm)

	* 新增成员：ExistingPVCVolumes

* [DynamicInstanceGroup](https://cloud.tencent.com/document/api/589/33981#DynamicInstanceGroup)

	* 新增成员：PodGpuCore, PodGpuMemory

* [DynamicInstanceGroupSpec](https://cloud.tencent.com/document/api/589/33981#DynamicInstanceGroupSpec)

	* 新增成员：GpuCore, GpuMemory, GpuShareScheme

* [ImageInfoV2](https://cloud.tencent.com/document/api/589/33981#ImageInfoV2)

* [ModifyDynamicInstanceForm](https://cloud.tencent.com/document/api/589/33981#ModifyDynamicInstanceForm)

	* 新增成员：ExistingPVCVolumes

* [PersistentVolume](https://cloud.tencent.com/document/api/589/33981#PersistentVolume)

	* 新增成员：ExistingPVCVolumes


### 第 168 次发布

发布时间：2026-12-21 01:55:38

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ScaleOutCluster](https://cloud.tencent.com/document/api/589/83952)

	* 新增入参：FromSharedResourceId


### 第 167 次发布

发布时间：2026-12-16 02:07:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddShellScriptTask](https://cloud.tencent.com/document/api/589/141512)

	* 新增入参：Cycle, StartDate, EndDate, ExecuteType

	* 新增出参：ScheduleId


新增数据结构：

* [Cycle](https://cloud.tencent.com/document/api/589/33981#Cycle)

### 第 166 次发布

发布时间：2026-12-15 01:57:16

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateCluster](https://cloud.tencent.com/document/api/589/83953)

	* 新增入参：CFSVolumes, KdcSource, ExternalKdcInfo

* [DescribeMetaDBInfo](https://cloud.tencent.com/document/api/589/137077)

	* 新增出参：TCQASoftwareList

* [InquiryPriceCreateInstance](https://cloud.tencent.com/document/api/589/33980)

	* 新增入参：KdcSource, ExternalKdcInfo

* [ModifySLInstance](https://cloud.tencent.com/document/api/589/110869)

	* 新增入参：NodeType


新增数据结构：

* [CFSVolumeInfo](https://cloud.tencent.com/document/api/589/33981#CFSVolumeInfo)
* [ExternalHdfsInfo](https://cloud.tencent.com/document/api/589/33981#ExternalHdfsInfo)
* [ExternalHdfsNameNode](https://cloud.tencent.com/document/api/589/33981#ExternalHdfsNameNode)
* [ExternalKdcInfo](https://cloud.tencent.com/document/api/589/33981#ExternalKdcInfo)
* [ExternalZkInfo](https://cloud.tencent.com/document/api/589/33981#ExternalZkInfo)
* [ServiceCredential](https://cloud.tencent.com/document/api/589/33981#ServiceCredential)
* [TCQASoftware](https://cloud.tencent.com/document/api/589/33981#TCQASoftware)

修改数据结构：

* [AirflowGitCredentialInput](https://cloud.tencent.com/document/api/589/33981#AirflowGitCredentialInput)

	* 新增成员：UserName

* [ClusterInstancesInfo](https://cloud.tencent.com/document/api/589/33981#ClusterInstancesInfo)

	* 新增成员：IsTerminateProtection, CFSVolumeList, SupportMultiDB, MetaDB, KdcSource

* [CustomMetaDBInfo](https://cloud.tencent.com/document/api/589/33981#CustomMetaDBInfo)

	* 新增成员：Clustertype

* [FlowParamsDesc](https://cloud.tencent.com/document/api/589/33981#FlowParamsDesc)

	* 新增成员：Tips

* [ImageInfoV2](https://cloud.tencent.com/document/api/589/33981#ImageInfoV2)

	* 新增成员：UserName

* [NodeHardwareInfo](https://cloud.tencent.com/document/api/589/33981#NodeHardwareInfo)

	* 新增成员：AutoScaleGroupName

* [PreExecuteFileSetting](https://cloud.tencent.com/document/api/589/33981#PreExecuteFileSetting)

	* 新增成员：NodeTypes, FailurePolicy

* [StageInfoDetail](https://cloud.tencent.com/document/api/589/33981#StageInfoDetail)

	* 新增成员：EndTime, StartTime

* [UserInfoForUserManager](https://cloud.tencent.com/document/api/589/33981#UserInfoForUserManager)

	* 新增成员：Password, Remark


### 第 165 次发布

发布时间：2026-12-09 02:07:56

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAirflowDagSource](https://cloud.tencent.com/document/api/589/142028)
* [ModifyAirflowDagSource](https://cloud.tencent.com/document/api/589/142027)

### 第 164 次发布

发布时间：2026-12-01 02:02:07

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddNodeResourceConfig](https://cloud.tencent.com/document/api/589/115194)

	* 新增入参：NodeType

* [InquiryPriceScaleOutInstance](https://cloud.tencent.com/document/api/589/34265)

	* 新增入参：NodeType


### 第 163 次发布

发布时间：2026-11-30 02:47:12

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddShellScriptTask](https://cloud.tencent.com/document/api/589/141512)

修改接口：

* [DescribeNodeDataDisks](https://cloud.tencent.com/document/api/589/115191)

	* 新增出参：ExtraPerformanceRange

* [DescribeNodeResourceConfigFast](https://cloud.tencent.com/document/api/589/115195)

	* 新增入参：NodeType

* [DescribeNodeSpec](https://cloud.tencent.com/document/api/589/120504)

	* 新增入参：NativeNodeType

* [ScaleOutInstance](https://cloud.tencent.com/document/api/589/34264)

	* 新增入参：NodeType

* [TerminateClusterNodes](https://cloud.tencent.com/document/api/589/90010)

	* 新增入参：PreScaleInScriptConfig


新增数据结构：

* [PreScaleInScriptConfig](https://cloud.tencent.com/document/api/589/33981#PreScaleInScriptConfig)

修改数据结构：

* [ComputeResourceAdvanceParams](https://cloud.tencent.com/document/api/589/33981#ComputeResourceAdvanceParams)

	* 新增成员：PublicKeyId

* [NodeHardwareInfo](https://cloud.tencent.com/document/api/589/33981#NodeHardwareInfo)

	* 新增成员：NodeType, ImageId, ImageName, GpuDriverVersion, CUDAVersion, CUDNNVersion, InstanceType, AgentInstalled


### 第 162 次发布

发布时间：2026-11-23 01:54:51

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateSLInstance](https://cloud.tencent.com/document/api/589/110872)

	* 新增入参：EnablePublicIP, SecurityGroupIds, TerminateProtection




## Elasticsearch Service(es) 版本：2025-01-01



## Elasticsearch Service(es) 版本：2018-04-16

### 第 119 次发布

发布时间：2026-12-24 02:03:05

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateServerlessSpaceUser](https://cloud.tencent.com/document/api/845/142590)

	* 新增入参：RoleType


修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/845/30634#InstanceInfo)

	* 新增成员：TlsVersion


### 第 118 次发布

发布时间：2026-12-22 01:56:18

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateServerlessSpaceUser](https://cloud.tencent.com/document/api/845/142590)

### 第 117 次发布

发布时间：2026-12-16 02:08:26

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [UpdateServerlessDi](https://cloud.tencent.com/document/api/845/142364)

新增数据结构：

* [DiSinkServerless](https://cloud.tencent.com/document/api/845/30634#DiSinkServerless)

### 第 116 次发布

发布时间：2026-12-14 01:56:32

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [RestartInstance](https://cloud.tencent.com/document/api/845/30630)

	* 新增入参：EnableGrayUpgrade, AcceptUnhealthyRisk

* [UpgradeInstance](https://cloud.tencent.com/document/api/845/36270)

	* 新增入参：EnableGrayUpgrade, AcceptUnhealthyRisk


新增数据结构：

* [GrayBatch](https://cloud.tencent.com/document/api/845/30634#GrayBatch)
* [GrayNodeState](https://cloud.tencent.com/document/api/845/30634#GrayNodeState)
* [GrayUpgradeOperation](https://cloud.tencent.com/document/api/845/30634#GrayUpgradeOperation)

修改数据结构：

* [Operation](https://cloud.tencent.com/document/api/845/30634#Operation)

	* 新增成员：GrayUpgrade


### 第 115 次发布

发布时间：2026-11-27 01:52:20

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [SearchServerlessSpaceData](https://cloud.tencent.com/document/api/845/141409)

### 第 114 次发布

发布时间：2026-11-24 02:10:17

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstance](https://cloud.tencent.com/document/api/845/30633)

	* 新增入参：EnableLvm


修改数据结构：

* [InstanceInfo](https://cloud.tencent.com/document/api/845/30634#InstanceInfo)

	* 新增成员：LvmStatus, LvmSwitchFlowId




## 腾讯电子签企业版(ess) 版本：2020-11-11

### 第 336 次发布

发布时间：2026-12-30 01:58:41

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateBatchSignPinsUrl](https://cloud.tencent.com/document/api/1323/143071)

新增数据结构：

* [StaffInfo](https://cloud.tencent.com/document/api/1323/70369#StaffInfo)

修改数据结构：

* [Admin](https://cloud.tencent.com/document/api/1323/70369#Admin)

	* 新增成员：UserId


### 第 335 次发布

发布时间：2026-12-25 01:59:27

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyFlowApproverPinCodes](https://cloud.tencent.com/document/api/1323/142849)

新增数据结构：

* [ApproverPinCode](https://cloud.tencent.com/document/api/1323/70369#ApproverPinCode)
* [ApproverPinUpdateResult](https://cloud.tencent.com/document/api/1323/70369#ApproverPinUpdateResult)
* [FlowApproverPinCodeInfo](https://cloud.tencent.com/document/api/1323/70369#FlowApproverPinCodeInfo)
* [FlowPinUpdateResult](https://cloud.tencent.com/document/api/1323/70369#FlowPinUpdateResult)

### 第 334 次发布

发布时间：2026-12-22 17:58:36

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**删除接口**：</font>

* RenewAutoSignLicense

### 第 333 次发布

发布时间：2026-12-22 17:04:38

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyOrganizationBusinessInfo](https://cloud.tencent.com/document/api/1323/142612)

修改接口：

* [CreateBatchQuickSignUrl](https://cloud.tencent.com/document/api/1323/101058)

	* 新增入参：JumpToDetail

* [CreateOrganizationAuthUrl](https://cloud.tencent.com/document/api/1323/105134)

	* 新增入参：AdminVerifyTypes

* [CreateUserVerifyUrl](https://cloud.tencent.com/document/api/1323/105961)

	* 新增入参：UserVerifyTypes


修改数据结构：

* [HasAuthOrganization](https://cloud.tencent.com/document/api/1323/70369#HasAuthOrganization)

	* 新增成员：SealIds, SealTypes

* [RegisterInfo](https://cloud.tencent.com/document/api/1323/70369#RegisterInfo)

	* 新增成员：AdminVerifyTypes


### 第 332 次发布

发布时间：2026-12-04 01:57:33

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateSchemeUrl](https://cloud.tencent.com/document/api/1323/70359)

	* 新增入参：SignConfig


新增数据结构：

* [SchemeUrlSignConfig](https://cloud.tencent.com/document/api/1323/70369#SchemeUrlSignConfig)

### 第 331 次发布

发布时间：2026-12-03 01:57:34

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ApproverInfo](https://cloud.tencent.com/document/api/1323/70369#ApproverInfo)

	* 新增成员：CertificateLevel, Intention

* [FlowCreateApprover](https://cloud.tencent.com/document/api/1323/70369#FlowCreateApprover)

	* 新增成员：SignInstructionContent, CertificateLevel

* [Intention](https://cloud.tencent.com/document/api/1323/70369#Intention)

	* 新增成员：VideoVerifyTimesLimit




## 腾讯电子签（基础版）(essbasic) 版本：2021-05-26

### 第 284 次发布

发布时间：2026-12-30 02:00:17

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateBatchSignPinsUrl](https://cloud.tencent.com/document/api/1420/143072)

新增数据结构：

* [StaffInfo](https://cloud.tencent.com/document/api/1420/61525#StaffInfo)

### 第 283 次发布

发布时间：2026-12-25 02:01:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyFlowApproverPinCodes](https://cloud.tencent.com/document/api/1420/142850)

新增数据结构：

* [ApproverPinCode](https://cloud.tencent.com/document/api/1420/61525#ApproverPinCode)
* [ApproverPinUpdateResult](https://cloud.tencent.com/document/api/1420/61525#ApproverPinUpdateResult)
* [FlowApproverPinCodeInfo](https://cloud.tencent.com/document/api/1420/61525#FlowApproverPinCodeInfo)
* [FlowPinUpdateResult](https://cloud.tencent.com/document/api/1420/61525#FlowPinUpdateResult)

### 第 282 次发布

发布时间：2026-12-21 01:57:40

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateConsoleLoginUrl](https://cloud.tencent.com/document/api/1420/61524)

	* 新增入参：AdminVerifyTypes

* [ModifyOrganizationBusinessInfo](https://cloud.tencent.com/document/api/1420/134160)

	* <font color="#dd0000">**修改入参**：</font>BizLicenseResourceId


### 第 281 次发布

发布时间：2026-12-11 01:58:12

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ChannelCreateBatchQuickSignUrl](https://cloud.tencent.com/document/api/1420/101059)

	* 新增入参：JumpToDetail


### 第 280 次发布

发布时间：2026-12-09 02:12:12

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [HasAuthOrganization](https://cloud.tencent.com/document/api/1420/61525#HasAuthOrganization)

	* 新增成员：SealIds, SealTypes




## 腾讯电子签（基础版）(essbasic) 版本：2020-12-22



## 人脸核身(faceid) 版本：2018-03-01

### 第 94 次发布

发布时间：2026-11-26 02:06:27

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [GetAttackDetail](https://cloud.tencent.com/document/api/1007/141365)

新增数据结构：

* [AttackRegion](https://cloud.tencent.com/document/api/1007/41958#AttackRegion)
* [Point](https://cloud.tencent.com/document/api/1007/41958#Point)



## 防火墙管理(fwm) 版本：2025-06-11

### 第 9 次发布

发布时间：2026-12-31 01:59:58

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAclTemplate](https://cloud.tencent.com/document/api/1812/143140)
* [DeleteAclTemplate](https://cloud.tencent.com/document/api/1812/143139)
* [DescribeAclPriorityConfig](https://cloud.tencent.com/document/api/1812/143143)
* [DescribeAclTemplates](https://cloud.tencent.com/document/api/1812/143138)
* [ModifyAclPriorityConfig](https://cloud.tencent.com/document/api/1812/143142)
* [ModifyAclTemplate](https://cloud.tencent.com/document/api/1812/143137)
* [ModifySecurityGroupRuleSequence](https://cloud.tencent.com/document/api/1812/143141)

新增数据结构：

* [AclRuleGroupRef](https://cloud.tencent.com/document/api/1812/133595#AclRuleGroupRef)
* [AclRuleRef](https://cloud.tencent.com/document/api/1812/133595#AclRuleRef)
* [AclTemplateInfo](https://cloud.tencent.com/document/api/1812/133595#AclTemplateInfo)
* [AclTemplateReplica](https://cloud.tencent.com/document/api/1812/133595#AclTemplateReplica)

### 第 8 次发布

发布时间：2026-12-30 02:02:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeEdgeAclRules](https://cloud.tencent.com/document/api/1812/133580)

	* 新增出参：OccupiedBitmap

* [DescribeNatAclRules](https://cloud.tencent.com/document/api/1812/133592)

	* 新增出参：OccupiedBitmap

* [DescribeOrganMembers](https://cloud.tencent.com/document/api/1812/133568)

	* 新增出参：WafSharerCandidates

* [DescribeSecurityGroupRules](https://cloud.tencent.com/document/api/1812/133573)

	* 新增出参：OccupiedBitmap

* [DescribeVpcAclRules](https://cloud.tencent.com/document/api/1812/133586)

	* 新增出参：OccupiedBitmap


修改数据结构：

* [Account](https://cloud.tencent.com/document/api/1812/133595#Account)

	* 新增成员：Member

* [OrganMemberItem](https://cloud.tencent.com/document/api/1812/133595#OrganMemberItem)

	* 新增成员：WafPayStatus, WafShareRole, WafSharer, WafSharedUsers, WafShareTaskPending, WafPendingUsers

* [ReceiveAccount](https://cloud.tencent.com/document/api/1812/133595#ReceiveAccount)

	* 新增成员：AppId




## 全球加速(ga2) 版本：2025-01-15

### 第 17 次发布

发布时间：2026-12-18 02:00:20

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [EndpointConfigurationInfo](https://cloud.tencent.com/document/api/1817/130045#EndpointConfigurationInfo)

修改数据结构：

* [EndpointGroupConfiguration](https://cloud.tencent.com/document/api/1817/130045#EndpointGroupConfiguration)

	* <font color="#dd0000">**修改成员**：</font>EndpointConfigurations

* [GlobalAcceleratorSet](https://cloud.tencent.com/document/api/1817/130045#GlobalAcceleratorSet)

	* 新增成员：WafProtectRegionType

* [RuleCondition](https://cloud.tencent.com/document/api/1817/130045#RuleCondition)

	* 新增成员：PathMatchType


### 第 16 次发布

发布时间：2026-11-25 01:54:36

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AcceleratorAreas](https://cloud.tencent.com/document/api/1817/130045#AcceleratorAreas)

	* 新增成员：AccelerateRegionName




## 游戏多媒体引擎(gme) 版本：2018-07-11

### 第 47 次发布

发布时间：2026-12-29 16:10:11

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**删除接口**：</font>

* CreateAgeDetectTask
* DescribeAgeDetectTask

<font color="#dd0000">**删除数据结构**：</font>

* AgeDetectTask
* AgeDetectTaskResult



## 数据加速器 GooseFS(goosefs) 版本：2022-05-19

### 第 28 次发布

发布时间：2026-12-16 02:13:35

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DataRepositoryTaskAttribute](https://cloud.tencent.com/document/api/1424/95076#DataRepositoryTaskAttribute)

	* 新增成员：FilePerSec, BytesPerSec


### 第 27 次发布

发布时间：2026-12-11 02:01:24

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ListClusters](https://cloud.tencent.com/document/api/1424/142212)

新增数据结构：

* [ClusterInfo](https://cloud.tencent.com/document/api/1424/95076#ClusterInfo)



## 云游戏(gs) 版本：2019-11-18

### 第 70 次发布

发布时间：2026-11-25 01:56:30

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AndroidInstance](https://cloud.tencent.com/document/api/1162/40743#AndroidInstance)

	* 新增成员：DPI, FPS




## 高性能应用服务(hai) 版本：2023-08-12

### 第 37 次发布

发布时间：2026-12-22 02:01:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateServiceConfigs](https://cloud.tencent.com/document/api/1721/127878)

	* 新增入参：ServiceName


### 第 36 次发布

发布时间：2026-12-15 02:03:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [UpdateInferServiceRenewFlag](https://cloud.tencent.com/document/api/1721/142323)

### 第 35 次发布

发布时间：2026-12-10 02:07:26

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [InquirePriceDeleteService](https://cloud.tencent.com/document/api/1721/142115)

新增数据结构：

* [ServiceRefundDetail](https://cloud.tencent.com/document/api/1721/101518#ServiceRefundDetail)

### 第 34 次发布

发布时间：2026-12-08 03:07:47

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [RenewInferService](https://cloud.tencent.com/document/api/1721/141914)



## 数学作业批改(hcm) 版本：2018-11-06

### 第 10 次发布

发布时间：2026-12-04 02:03:53

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**预下线接口**：</font>

* Evaluation



## iOA 零信任安全管理系统(ioa) 版本：2022-06-01

### 第 52 次发布

发布时间：2026-12-24 02:11:55

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateINacNetDev](https://cloud.tencent.com/document/api/1092/142746)
* [DeleteINacNetDev](https://cloud.tencent.com/document/api/1092/142745)
* [DescribeINacNetDeviceList](https://cloud.tencent.com/document/api/1092/142744)
* [ModifyINacNetDevConfig](https://cloud.tencent.com/document/api/1092/142743)

新增数据结构：

* [CreateINacNetDevData](https://cloud.tencent.com/document/api/1092/102488#CreateINacNetDevData)
* [DescribeINacNetDeviceListData](https://cloud.tencent.com/document/api/1092/102488#DescribeINacNetDeviceListData)
* [NetDevRadiusInfo](https://cloud.tencent.com/document/api/1092/102488#NetDevRadiusInfo)
* [NetDeviceDetail](https://cloud.tencent.com/document/api/1092/102488#NetDeviceDetail)

修改数据结构：

* [DeviceDetail](https://cloud.tencent.com/document/api/1092/102488#DeviceDetail)

	* 新增成员：ActiveStatus, LatestLoginTime


### 第 51 次发布

发布时间：2026-12-04 02:05:07

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteBusinessResource](https://cloud.tencent.com/document/api/1092/141825)

### 第 50 次发布

发布时间：2026-11-24 02:29:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDeviceSecurityInfo](https://cloud.tencent.com/document/api/1092/138821)

	* 新增入参：DomainInstanceId




## 物联网开发平台(iotexplorer) 版本：2019-04-23

### 第 172 次发布

发布时间：2026-12-21 02:04:20

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePrivateCA](https://cloud.tencent.com/document/api/1081/139885)

	* 新增入参：InstanceId

* [DeletePrivateCA](https://cloud.tencent.com/document/api/1081/139884)

	* 新增入参：InstanceId

* [DeleteProductPrivateCA](https://cloud.tencent.com/document/api/1081/139883)

	* 新增入参：InstanceId

* [DescribePrivateCA](https://cloud.tencent.com/document/api/1081/139881)

	* 新增入参：InstanceId

* [DescribePrivateCABindedProducts](https://cloud.tencent.com/document/api/1081/139880)

	* 新增入参：InstanceId

* [DescribePrivateCAs](https://cloud.tencent.com/document/api/1081/139879)

	* 新增入参：InstanceId

* [DescribeProductCA](https://cloud.tencent.com/document/api/1081/139878)

	* 新增入参：InstanceId

* [UpdatePrivateCA](https://cloud.tencent.com/document/api/1081/139877)

	* 新增入参：InstanceId

* [UpdateProductPrivateCA](https://cloud.tencent.com/document/api/1081/139876)

	* 新增入参：InstanceId


### 第 171 次发布

发布时间：2026-12-17 02:18:46

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteCloudStorageVideo](https://cloud.tencent.com/document/api/1081/142387)

### 第 170 次发布

发布时间：2026-12-09 02:27:55

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [VodCloudStorageEvent](https://cloud.tencent.com/document/api/1081/34988#VodCloudStorageEvent)

	* 新增成员：Data, UploadStatus


### 第 169 次发布

发布时间：2026-12-01 02:14:19

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTopicRule](https://cloud.tencent.com/document/api/1081/50233)

	* 新增入参：InstanceId

* [GetTopicRuleList](https://cloud.tencent.com/document/api/1081/50228)

	* 新增入参：InstanceId

* [SearchTopicRule](https://cloud.tencent.com/document/api/1081/50226)

	* 新增入参：InstanceId


修改数据结构：

* [TopicRule](https://cloud.tencent.com/document/api/1081/34988#TopicRule)

	* 新增成员：InstanceId

* [TopicRuleInfo](https://cloud.tencent.com/document/api/1081/34988#TopicRuleInfo)

	* 新增成员：InstanceId




## 智能视图计算平台(iss) 版本：2023-05-17

### 第 41 次发布

发布时间：2026-12-17 02:24:50

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeRecordPlaybackUrl](https://cloud.tencent.com/document/api/1344/95933)

	* 新增入参：Scale


### 第 40 次发布

发布时间：2026-12-03 02:11:12

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ControlCloudRecord](https://cloud.tencent.com/document/api/1344/141670)

修改数据结构：

* [RecordPlaybackUrl](https://cloud.tencent.com/document/api/1344/95952#RecordPlaybackUrl)

	* 新增成员：Flv

* [RecordTimeLine](https://cloud.tencent.com/document/api/1344/95952#RecordTimeLine)

	* 新增成员：FlvUrl




## 云数据库 KeeWiDB(keewidb) 版本：2022-03-08

### 第 15 次发布

发布时间：2026-12-03 02:12:14

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DisableReplicaReadonly](https://cloud.tencent.com/document/api/1520/141672)
* [EnableReplicaReadonly](https://cloud.tencent.com/document/api/1520/141671)



## 密钥管理系统(kms) 版本：2019-01-18

### 第 35 次发布

发布时间：2026-12-24 02:20:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [Decrypt](https://cloud.tencent.com/document/api/573/34429)

	* 新增入参：KemKdf, DekWrapAlgorithm

	* 新增出参：KemCiphertext, KemAlgorithm, DekWrapAlgorithm

* [GenerateDataKey](https://cloud.tencent.com/document/api/573/34419)

	* 新增入参：KemKdf, DekWrapAlgorithm

	* 新增出参：KemCiphertext, KemAlgorithm, DekWrapAlgorithm

* [GetDataKeyPlaintext](https://cloud.tencent.com/document/api/573/120154)

	* 新增入参：KemKdf, DekWrapAlgorithm

	* 新增出参：KemCiphertext, KemAlgorithm, DekWrapAlgorithm


### 第 34 次发布

发布时间：2026-11-27 02:08:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [GetServiceStatus](https://cloud.tencent.com/document/api/573/34417)

	* 新增出参：CmkExtPackCount


### 第 33 次发布

发布时间：2026-11-26 02:22:05

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ExclusiveHSM](https://cloud.tencent.com/document/api/573/34431#ExclusiveHSM)

	* 新增成员：CmkUserCount, CmkLimit




## 轻量应用服务器(lighthouse) 版本：2020-03-24

### 第 83 次发布

发布时间：2026-12-07 02:25:47

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ResetInstancesPassword](https://cloud.tencent.com/document/api/1207/55546)

	* 新增入参：Username




## 云直播CSS(live) 版本：2018-08-01

### 第 206 次发布

发布时间：2026-12-31 02:13:35

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateLiveSmartEraseTemplate](https://cloud.tencent.com/document/api/267/138608)

	* <font color="#dd0000">**删除入参**：</font>DisplayMode

* [ModifyLiveSmartEraseTemplate](https://cloud.tencent.com/document/api/267/138941)

	* <font color="#dd0000">**删除入参**：</font>DisplayMode


### 第 205 次发布

发布时间：2026-12-30 02:16:06

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateManagedEditingLive](https://cloud.tencent.com/document/api/267/143076)
* [CreateManagedRealtimeSession](https://cloud.tencent.com/document/api/267/143073)
* [DescribeAvatarEditingSwitchResult](https://cloud.tencent.com/document/api/267/143075)
* [EnhanceAvatarEditingPrompt](https://cloud.tencent.com/document/api/267/143074)

新增数据结构：

* [LiveAvatarRtcInfo](https://cloud.tencent.com/document/api/267/20474#LiveAvatarRtcInfo)

### 第 204 次发布

发布时间：2026-12-29 02:13:43

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAvatarEditingLive](https://cloud.tencent.com/document/api/267/140725)

	* 新增入参：Images

	* <font color="#dd0000">**删除入参**：</font>ImageUrls

	* <font color="#dd0000">**修改入参**：</font>Enhance

* [SwitchAvatarEditingScene](https://cloud.tencent.com/document/api/267/140722)

	* 新增入参：Images

	* <font color="#dd0000">**删除入参**：</font>ImageUrls

	* <font color="#dd0000">**修改入参**：</font>Enhance


### 第 203 次发布

发布时间：2026-12-22 02:12:18

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [SendAvatarRealtimeCommand](https://cloud.tencent.com/document/api/267/142591)

### 第 202 次发布

发布时间：2026-12-21 02:12:40

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAvatarEditingLive](https://cloud.tencent.com/document/api/267/140725)

	* 新增入参：Model, ImageUrls, Prompt, Enhance

	* <font color="#dd0000">**修改入参**：</font>ImageUrl

* [CreateAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141597)

	* 新增入参：Model, Persona

* [SwitchAvatarEditingScene](https://cloud.tencent.com/document/api/267/140722)

	* 新增入参：Model, Prompt, ImageUrls, Enhance

	* 新增出参：SwitchId, Status


### 第 201 次发布

发布时间：2026-12-17 02:29:12

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeDomainBlackWhiteIpList](https://cloud.tencent.com/document/api/267/142389)

### 第 200 次发布

发布时间：2026-12-08 03:33:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAvatarEditingLive](https://cloud.tencent.com/document/api/267/140725)

	* 新增入参：PublishCdnUrl

	* 新增出参：RelayTaskId


### 第 199 次发布

发布时间：2026-12-03 02:14:41

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteCustomDictTemplate](https://cloud.tencent.com/document/api/267/141674)
* [DeleteSubtitleTemplate](https://cloud.tencent.com/document/api/267/141673)

修改接口：

* [CreateLiveTranscodeTemplate](https://cloud.tencent.com/document/api/267/32646)

	* 新增入参：HlsContainerFormat, HlsMp4VideoCodecTag, OpenFaceBlur, Loudness, SubtitleTemplateId, AudioSampleRate, AudioChannels, PassthroughSEI, IdleStopTime, MaxVideoBitrate

* [ModifyLiveTranscodeTemplate](https://cloud.tencent.com/document/api/267/32640)

	* 新增入参：HlsContainerFormat, HlsMp4VideoCodecTag, OpenFaceBlur, Loudness, SubtitleTemplateId, AudioSampleRate, AudioChannels, PassthroughSEI, IdleStopTime, MaxVideoBitrate


### 第 198 次发布

发布时间：2026-12-01 02:24:02

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141597)
* [DescribeAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141596)
* [InterruptAvatarRealtime](https://cloud.tencent.com/document/api/267/141595)
* [SendAvatarRealtimeText](https://cloud.tencent.com/document/api/267/141594)
* [StopAvatarRealtimeSession](https://cloud.tencent.com/document/api/267/141593)
* [SwitchAvatarRealtimePrompt](https://cloud.tencent.com/document/api/267/141592)

新增数据结构：

* [LiveAvatarMaterials](https://cloud.tencent.com/document/api/267/20474#LiveAvatarMaterials)

### 第 197 次发布

发布时间：2026-11-30 03:34:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateCustomDictTemplate](https://cloud.tencent.com/document/api/267/141520)
* [CreateSubtitleTemplate](https://cloud.tencent.com/document/api/267/141519)
* [DescribeCustomDictTemplate](https://cloud.tencent.com/document/api/267/141518)
* [DescribeCustomDictTemplates](https://cloud.tencent.com/document/api/267/141517)
* [DescribeSubtitleTemplate](https://cloud.tencent.com/document/api/267/141516)
* [DescribeSubtitleTemplates](https://cloud.tencent.com/document/api/267/141515)
* [ModifyCustomDictTemplate](https://cloud.tencent.com/document/api/267/141514)
* [ModifySubtitleTemplate](https://cloud.tencent.com/document/api/267/141513)

新增数据结构：

* [HotWordsTemplate](https://cloud.tencent.com/document/api/267/20474#HotWordsTemplate)
* [SubtitleTemplate](https://cloud.tencent.com/document/api/267/20474#SubtitleTemplate)
* [TermPhrase](https://cloud.tencent.com/document/api/267/20474#TermPhrase)

### 第 196 次发布

发布时间：2026-11-27 02:10:11

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AvatarRoomInfo](https://cloud.tencent.com/document/api/267/20474#AvatarRoomInfo)

	* 新增成员：RoomType, AvatarAigcImageUrl


### 第 195 次发布

发布时间：2026-11-24 02:47:53

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [StartLiveSubtitle](https://cloud.tencent.com/document/api/267/141278)
* [StopLiveSubtitle](https://cloud.tencent.com/document/api/267/141277)



## Web 与 Agent 开发部署平台 Makers(makers) 版本：2026-11-13

### 第 11 次发布

发布时间：2026-12-31 02:15:56

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribePlatformMiddlewareEnvs](https://cloud.tencent.com/document/api/1847/143147)
* [DescribePlatformMiddlewareKvBinds](https://cloud.tencent.com/document/api/1847/143146)
* [ModifyPlatformMiddlewareEnvs](https://cloud.tencent.com/document/api/1847/143145)
* [ModifyPlatformMiddlewareKvBinds](https://cloud.tencent.com/document/api/1847/143144)

新增数据结构：

* [PlatformMiddlewareEnvItem](https://cloud.tencent.com/document/api/1847/141002#PlatformMiddlewareEnvItem)
* [PlatformMiddlewareKvBind](https://cloud.tencent.com/document/api/1847/141002#PlatformMiddlewareKvBind)
* [PlatformMiddlewareKvBindItem](https://cloud.tencent.com/document/api/1847/141002#PlatformMiddlewareKvBindItem)

### 第 10 次发布

发布时间：2026-12-29 02:16:04

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyDomainHttpConfig](https://cloud.tencent.com/document/api/1847/143012)

修改数据结构：

* [ForceRedirectConfig](https://cloud.tencent.com/document/api/1847/141002#ForceRedirectConfig)

	* <font color="#dd0000">**修改成员**：</font>Switch, RedirectStatusCode

* [HstsConfig](https://cloud.tencent.com/document/api/1847/141002#HstsConfig)

	* <font color="#dd0000">**修改成员**：</font>Switch, MaxAge, IncludeSubDomains, Preload

* [SwitchConfig](https://cloud.tencent.com/document/api/1847/141002#SwitchConfig)

	* <font color="#dd0000">**修改成员**：</font>Switch


### 第 9 次发布

发布时间：2026-12-25 02:18:32

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeletePlatformMiddleware](https://cloud.tencent.com/document/api/1847/142855)
* [DescribePlatformMiddleware](https://cloud.tencent.com/document/api/1847/142854)
* [DescribePlatformMiddlewareToken](https://cloud.tencent.com/document/api/1847/142853)
* [ModifyPlatformMiddleware](https://cloud.tencent.com/document/api/1847/142852)

新增数据结构：

* [MiddlewareScript](https://cloud.tencent.com/document/api/1847/141002#MiddlewareScript)

### 第 8 次发布

发布时间：2026-12-18 02:15:44

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BindKVNamespaceToProject](https://cloud.tencent.com/document/api/1847/142444)
* [CreateKVNamespace](https://cloud.tencent.com/document/api/1847/142443)
* [DeleteKVNamespace](https://cloud.tencent.com/document/api/1847/142442)
* [DeleteKVRecord](https://cloud.tencent.com/document/api/1847/142441)
* [DescribeKVBindings](https://cloud.tencent.com/document/api/1847/142440)
* [DescribeKVKeys](https://cloud.tencent.com/document/api/1847/142439)
* [DescribeKVNamespaces](https://cloud.tencent.com/document/api/1847/142438)
* [DescribeKVRecord](https://cloud.tencent.com/document/api/1847/142437)
* [PutKVRecord](https://cloud.tencent.com/document/api/1847/142436)
* [UnbindKVNamespaceFromProject](https://cloud.tencent.com/document/api/1847/142435)

新增数据结构：

* [KVBindingItem](https://cloud.tencent.com/document/api/1847/141002#KVBindingItem)
* [KVNamespaceItem](https://cloud.tencent.com/document/api/1847/141002#KVNamespaceItem)

### 第 7 次发布

发布时间：2026-12-15 02:17:37

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateEnvironment](https://cloud.tencent.com/document/api/1847/142326)
* [CreateEventSubscriptions](https://cloud.tencent.com/document/api/1847/142331)
* [DeleteEnvironment](https://cloud.tencent.com/document/api/1847/142325)
* [DeleteEventSubscriptions](https://cloud.tencent.com/document/api/1847/142330)
* [DescribeEventSubscriptions](https://cloud.tencent.com/document/api/1847/142329)
* [ModifyEnvironment](https://cloud.tencent.com/document/api/1847/142324)
* [ModifyEventSubscriptions](https://cloud.tencent.com/document/api/1847/142328)

新增数据结构：

* [EnvironmentVariableInput](https://cloud.tencent.com/document/api/1847/141002#EnvironmentVariableInput)
* [EventSubscription](https://cloud.tencent.com/document/api/1847/141002#EventSubscription)

### 第 6 次发布

发布时间：2026-12-10 02:22:16

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeAgentMetricsByZone](https://cloud.tencent.com/document/api/1847/142124)
* [DescribeBlobStats](https://cloud.tencent.com/document/api/1847/142123)
* [DescribeCloudFunctionMetrics](https://cloud.tencent.com/document/api/1847/142122)
* [DescribeCloudFunctionProjectRequestCount](https://cloud.tencent.com/document/api/1847/142121)
* [DescribeTimingFunctionAnalysisData](https://cloud.tencent.com/document/api/1847/142120)
* [DescribeTimingFunctionRequestCountData](https://cloud.tencent.com/document/api/1847/142119)
* [DescribeTimingL7StatusCategoryData](https://cloud.tencent.com/document/api/1847/142118)
* [DescribeZoneL7AnalysisData](https://cloud.tencent.com/document/api/1847/142117)

新增数据结构：

* [AgentMetricChart](https://cloud.tencent.com/document/api/1847/141002#AgentMetricChart)
* [AgentMetricPoint](https://cloud.tencent.com/document/api/1847/141002#AgentMetricPoint)
* [AgentOverviewItem](https://cloud.tencent.com/document/api/1847/141002#AgentOverviewItem)
* [AgentZoneProjectMetric](https://cloud.tencent.com/document/api/1847/141002#AgentZoneProjectMetric)
* [AnalysisFilter](https://cloud.tencent.com/document/api/1847/141002#AnalysisFilter)
* [BlobStoragePoint](https://cloud.tencent.com/document/api/1847/141002#BlobStoragePoint)
* [BlobTimeSeriesItem](https://cloud.tencent.com/document/api/1847/141002#BlobTimeSeriesItem)
* [CloudFunctionErrorRatePoint](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionErrorRatePoint)
* [CloudFunctionMaxAvgPoint](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionMaxAvgPoint)
* [CloudFunctionMemDurationPoint](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionMemDurationPoint)
* [CloudFunctionMetricsData](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionMetricsData)
* [CloudFunctionMetricsScope](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionMetricsScope)
* [CloudFunctionMetricsSeries](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionMetricsSeries)
* [CloudFunctionPathTopItem](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionPathTopItem)
* [CloudFunctionProjectRequestCountData](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionProjectRequestCountData)
* [CloudFunctionProjectRequestCountItem](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionProjectRequestCountItem)
* [CloudFunctionProjectRequestCountScope](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionProjectRequestCountScope)
* [CloudFunctionRequestCountPoint](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionRequestCountPoint)
* [CloudFunctionStatusCodePoint](https://cloud.tencent.com/document/api/1847/141002#CloudFunctionStatusCodePoint)
* [GroupedTypeValueItem](https://cloud.tencent.com/document/api/1847/141002#GroupedTypeValueItem)
* [L7AnalysisDataItem](https://cloud.tencent.com/document/api/1847/141002#L7AnalysisDataItem)
* [MetricTypeValue](https://cloud.tencent.com/document/api/1847/141002#MetricTypeValue)
* [TimingDetail](https://cloud.tencent.com/document/api/1847/141002#TimingDetail)

### 第 5 次发布

发布时间：2026-12-09 02:50:07

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BindDatabase](https://cloud.tencent.com/document/api/1847/142043)
* [CreateDatabase](https://cloud.tencent.com/document/api/1847/142042)
* [DeleteDatabase](https://cloud.tencent.com/document/api/1847/142041)
* [DescribeDatabaseBindings](https://cloud.tencent.com/document/api/1847/142040)
* [DescribeDatabaseDetail](https://cloud.tencent.com/document/api/1847/142039)
* [DescribeDatabaseObjects](https://cloud.tencent.com/document/api/1847/142038)
* [DescribeDatabaseQuota](https://cloud.tencent.com/document/api/1847/142037)
* [DescribeDatabases](https://cloud.tencent.com/document/api/1847/142036)
* [DescribeProjectDatabases](https://cloud.tencent.com/document/api/1847/142035)
* [ExecuteDatabaseStatement](https://cloud.tencent.com/document/api/1847/142034)
* [ModifyDatabaseBinding](https://cloud.tencent.com/document/api/1847/142033)
* [RevealDatabaseCredential](https://cloud.tencent.com/document/api/1847/142032)
* [RotateDatabaseCredential](https://cloud.tencent.com/document/api/1847/142031)
* [UnbindDatabase](https://cloud.tencent.com/document/api/1847/142030)

新增数据结构：

* [Database](https://cloud.tencent.com/document/api/1847/141002#Database)
* [DatabaseBinding](https://cloud.tencent.com/document/api/1847/141002#DatabaseBinding)
* [DatabaseFilter](https://cloud.tencent.com/document/api/1847/141002#DatabaseFilter)
* [DatabaseTable](https://cloud.tencent.com/document/api/1847/141002#DatabaseTable)
* [ProjectDatabase](https://cloud.tencent.com/document/api/1847/141002#ProjectDatabase)

### 第 4 次发布

发布时间：2026-12-01 02:26:50

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CancelDeployment](https://cloud.tencent.com/document/api/1847/141601)
* [CreateTenantToken](https://cloud.tencent.com/document/api/1847/141600)
* [DeleteTokens](https://cloud.tencent.com/document/api/1847/141599)
* [RevertDeployment](https://cloud.tencent.com/document/api/1847/141598)

修改接口：

* [CreateProject](https://cloud.tencent.com/document/api/1847/141000)

	* 新增入参：BuildMachine

* [ModifyProject](https://cloud.tencent.com/document/api/1847/140988)

	* 新增入参：BuildMachine


新增数据结构：

* [TenantTokenData](https://cloud.tencent.com/document/api/1847/141002#TenantTokenData)

### 第 3 次发布

发布时间：2026-11-26 02:27:52

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [BlockProject](https://cloud.tencent.com/document/api/1847/141366)

### 第 2 次发布

发布时间：2026-11-25 02:10:39

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Project](https://cloud.tencent.com/document/api/1847/141002#Project)

	* 新增成员：BuildMachine




## 多网聚合加速(mna) 版本：2021-01-19

### 第 42 次发布

发布时间：2026-12-30 02:20:06

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [HardwareInfo](https://cloud.tencent.com/document/api/1385/55846#HardwareInfo)

	* 新增成员：HardwareId, AccessScope, AllowedClusterIds, AccessClustersSource, AllowedRegions


### 第 41 次发布

发布时间：2026-11-30 03:43:21

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DeviceBaseInfo](https://cloud.tencent.com/document/api/1385/55846#DeviceBaseInfo)

	* 新增成员：AllowedClusterIds, AccessClustersSource

* [GatewayClusterInfo](https://cloud.tencent.com/document/api/1385/55846#GatewayClusterInfo)

	* 新增成员：ManualIsolated, Available

* [GroupInfo](https://cloud.tencent.com/document/api/1385/55846#GroupInfo)

	* 新增成员：AccessClustersConfigured, AllowedClusterIds




## 云数据库 MongoDB(mongodb) 版本：2019-07-25

### 第 81 次发布

发布时间：2026-12-25 02:20:42

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateInstanceUser](https://cloud.tencent.com/document/api/240/139303)

	* 新增入参：AccountStatus


修改数据结构：

* [InstanceUserInfo](https://cloud.tencent.com/document/api/240/38576#InstanceUserInfo)

	* 新增成员：AccountStatus




## 云数据库 MongoDB(mongodb) 版本：2018-04-08



## 腾讯云可观测平台(monitor) 版本：2023-06-16

### 第 19 次发布

发布时间：2026-12-08 03:48:21

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AlarmNotifyHistory](https://cloud.tencent.com/document/api/248/115881#AlarmNotifyHistory)

	* 新增成员：PolicyExists


### 第 18 次发布

发布时间：2026-12-03 02:21:13

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SessionInfo](https://cloud.tencent.com/document/api/248/115881#SessionInfo)

	* 新增成员：ThinkingLevel




## 腾讯云可观测平台(monitor) 版本：2018-07-24

### 第 175 次发布

发布时间：2026-12-30 02:21:34

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DeleteGrafanaNotificationChannel](https://cloud.tencent.com/document/api/248/79213)

	* 新增入参：ChannelIds

	* <font color="#dd0000">**修改入参**：</font>ChannelIDs

* [DescribeGrafanaNotificationChannels](https://cloud.tencent.com/document/api/248/79206)

	* 新增入参：ChannelIds


修改数据结构：

* [IntegrationConfiguration](https://cloud.tencent.com/document/api/248/30354#IntegrationConfiguration)

	* 新增成员：MonitorName, MonitorType


### 第 174 次发布

发布时间：2026-12-23 02:21:49

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [StaffInfo](https://cloud.tencent.com/document/api/248/30354#StaffInfo)

	* 新增成员：ShiftDays


### 第 173 次发布

发布时间：2026-12-10 02:25:18

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [DataPoint](https://cloud.tencent.com/document/api/248/30354#DataPoint)

	* 新增成员：P50Values, P90Values, P95Values, P99Values

* [PrometheusClusterAgentBasic](https://cloud.tencent.com/document/api/248/30354#PrometheusClusterAgentBasic)

	* 新增成员：ScrapeInterval


### 第 172 次发布

发布时间：2026-11-25 02:13:06

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddSubnetToManagedCluster](https://cloud.tencent.com/document/api/248/141319)



## 媒体处理(mps) 版本：2019-06-12

### 第 268 次发布

发布时间：2026-12-29 02:20:46

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AiAnalysisTaskReelOutput](https://cloud.tencent.com/document/api/862/37615#AiAnalysisTaskReelOutput)

	* 新增成员：VideoFileId, VideoFileIds, ScriptFileId

* [MediaTranscodeItem](https://cloud.tencent.com/document/api/862/37615#MediaTranscodeItem)

	* 新增成员：FileId

* [SubtitleResult](https://cloud.tencent.com/document/api/862/37615#SubtitleResult)

	* 新增成员：SubtitleEmbedFileId

* [SubtitleTransResultItem](https://cloud.tencent.com/document/api/862/37615#SubtitleTransResultItem)

	* 新增成员：SubtitleEmbedFileId

* [VODOutputStorage](https://cloud.tencent.com/document/api/862/37615#VODOutputStorage)

	* 新增成员：AccessRegion


### 第 267 次发布

发布时间：2026-12-28 02:20:36

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [QueryHunyuan3DTask](https://cloud.tencent.com/document/api/862/142899)
* [SubmitHunyuan3DTask](https://cloud.tencent.com/document/api/862/142898)

新增数据结构：

* [File3D](https://cloud.tencent.com/document/api/862/37615#File3D)
* [ViewImage](https://cloud.tencent.com/document/api/862/37615#ViewImage)

### 第 266 次发布

发布时间：2026-12-22 02:19:04

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [CreateOutputInfo](https://cloud.tencent.com/document/api/862/37615#CreateOutputInfo)

	* 新增成员：State

* [ModifyOutputInfo](https://cloud.tencent.com/document/api/862/37615#ModifyOutputInfo)

	* 新增成员：State

* [OverrideEraseParameter](https://cloud.tencent.com/document/api/862/37615#OverrideEraseParameter)


### 第 265 次发布

发布时间：2026-12-08 03:49:14

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAgentWhiteModelTask](https://cloud.tencent.com/document/api/862/141916)
* [DescribeAgentWhiteModelTask](https://cloud.tencent.com/document/api/862/141915)

<font color="#dd0000">**删除接口**：</font>

* QueryHunyuan3DTask
* SubmitHunyuan3DTask

新增数据结构：

* [WhiteModelContent](https://cloud.tencent.com/document/api/862/37615#WhiteModelContent)
* [WhiteModelUsage](https://cloud.tencent.com/document/api/862/37615#WhiteModelUsage)

<font color="#dd0000">**删除数据结构**：</font>

* File3D
* ViewImage

### 第 264 次发布

发布时间：2026-12-07 02:35:32

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SubmitHunyuan3DTask](https://cloud.tencent.com/document/api/862/142898)

	* 新增入参：FaceStrictMode, SeamLess, TexRes, TexFmt, BakeLighting, AoStrength, AddRma, Footnote


### 第 263 次发布

发布时间：2026-12-03 02:21:38

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ImageEraseObjectConfig](https://cloud.tencent.com/document/api/862/37615#ImageEraseObjectConfig)

修改数据结构：

* [ImageEraseConfig](https://cloud.tencent.com/document/api/862/37615#ImageEraseConfig)

	* 新增成员：ImageEraseObject


### 第 262 次发布

发布时间：2026-12-01 02:31:54

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ProcessImage](https://cloud.tencent.com/document/api/862/112896)

	* 新增入参：TaskNotifyConfig

* [SubmitHunyuan3DTask](https://cloud.tencent.com/document/api/862/142898)

	* 新增入参：ModelVersion


### 第 261 次发布

发布时间：2026-11-26 02:33:42

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AigcAudioReferenceAudioInfo](https://cloud.tencent.com/document/api/862/37615#AigcAudioReferenceAudioInfo)

	* 新增成员：ReferenceType


### 第 260 次发布

发布时间：2026-11-23 02:19:37

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [VoiceInfo](https://cloud.tencent.com/document/api/862/37615#VoiceInfo)

	* 新增成员：CreatedAt, UpdatedAt




## 消息队列 MQTT 版(mqtt) 版本：2024-05-16

### 第 37 次发布

发布时间：2026-11-23 02:21:55

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAuthorizationPolicy](https://cloud.tencent.com/document/api/1778/111079)

	* 新增入参：ResourceItems

* [ModifyAuthorizationPolicy](https://cloud.tencent.com/document/api/1778/111072)

	* 新增入参：ResourceItems


修改数据结构：

* [AuthorizationPolicyItem](https://cloud.tencent.com/document/api/1778/111031#AuthorizationPolicyItem)

	* 新增成员：ResourceItems




## TDSQL Nexa(nexa) 版本：2026-07-13

### 第 1 次发布

发布时间：2026-12-10 14:27:14

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateInstanceAccount](https://cloud.tencent.com/document/api/1845/142161)
* [CreateInstances](https://cloud.tencent.com/document/api/1845/142169)
* [DescribeInstanceAccounts](https://cloud.tencent.com/document/api/1845/142160)
* [DescribeInstanceConnection](https://cloud.tencent.com/document/api/1845/142176)
* [DescribeInstanceDetail](https://cloud.tencent.com/document/api/1845/142175)
* [DescribeInstanceEngines](https://cloud.tencent.com/document/api/1845/142166)
* [DescribeInstanceNTS](https://cloud.tencent.com/document/api/1845/142165)
* [DescribeInstances](https://cloud.tencent.com/document/api/1845/142168)
* [DescribeSaleInfo](https://cloud.tencent.com/document/api/1845/142179)
* [DescribeSpecs](https://cloud.tencent.com/document/api/1845/142178)
* [DescribeVersions](https://cloud.tencent.com/document/api/1845/142174)
* [DescribeWideTableEngine](https://cloud.tencent.com/document/api/1845/142163)
* [DestroyInstances](https://cloud.tencent.com/document/api/1845/142173)
* [IsolateInstances](https://cloud.tencent.com/document/api/1845/142172)
* [ModifyInstanceAccountPassword](https://cloud.tencent.com/document/api/1845/142159)
* [ReleaseIsolatedInstances](https://cloud.tencent.com/document/api/1845/142171)

新增数据结构：

* [AccountInfo](https://cloud.tencent.com/document/api/1845/142180#AccountInfo)
* [AiEngineSpec](https://cloud.tencent.com/document/api/1845/142180#AiEngineSpec)
* [AnalysisSpec](https://cloud.tencent.com/document/api/1845/142180#AnalysisSpec)
* [ConnectionEndpoint](https://cloud.tencent.com/document/api/1845/142180#ConnectionEndpoint)
* [EngineConfig](https://cloud.tencent.com/document/api/1845/142180#EngineConfig)
* [InstanceListItem](https://cloud.tencent.com/document/api/1845/142180#InstanceListItem)
* [NTSSpec](https://cloud.tencent.com/document/api/1845/142180#NTSSpec)
* [SaleRegionInfo](https://cloud.tencent.com/document/api/1845/142180#SaleRegionInfo)
* [SaleZoneInfo](https://cloud.tencent.com/document/api/1845/142180#SaleZoneInfo)
* [SearchSpec](https://cloud.tencent.com/document/api/1845/142180#SearchSpec)
* [SpecItem](https://cloud.tencent.com/document/api/1845/142180#SpecItem)
* [VersionInfo](https://cloud.tencent.com/document/api/1845/142180#VersionInfo)
* [WideTableNodeInfo](https://cloud.tencent.com/document/api/1845/142180#WideTableNodeInfo)
* [WideTableSpec](https://cloud.tencent.com/document/api/1845/142180#WideTableSpec)



## 流计算 Oceanus(oceanus) 版本：2019-04-22

### 第 100 次发布

发布时间：2026-12-14 02:23:08

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeJobSavepoint](https://cloud.tencent.com/document/api/849/74226)

	* 新增入参：JobInstanceSerialId


### 第 99 次发布

发布时间：2026-12-10 02:30:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateJob](https://cloud.tencent.com/document/api/849/52009)

	* <font color="#dd0000">**删除入参**：</font>EncodeFlag

* [CreateJobConfig](https://cloud.tencent.com/document/api/849/52004)

	* <font color="#dd0000">**删除入参**：</font>EncodeFlag

* [CreateMetaTable](https://cloud.tencent.com/document/api/849/135776)

	* <font color="#dd0000">**删除入参**：</font>EncodeFlag

* [ModifyJob](https://cloud.tencent.com/document/api/849/75553)

	* <font color="#dd0000">**删除入参**：</font>EncodeFlag

* [TriggerJobSavepoint](https://cloud.tencent.com/document/api/849/75095)

	* <font color="#dd0000">**删除入参**：</font>EncodeFlag


新增数据结构：

* [RuntimeVar](https://cloud.tencent.com/document/api/849/52010#RuntimeVar)

修改数据结构：

* [RunJobDescription](https://cloud.tencent.com/document/api/849/52010#RunJobDescription)

	* 新增成员：RuntimeVars


### 第 98 次发布

发布时间：2026-12-09 03:05:56

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateJob](https://cloud.tencent.com/document/api/849/52009)

	* 新增入参：RunningMode, ScheduleEnabled, EncodeFlag

* [CreateJobConfig](https://cloud.tencent.com/document/api/849/52004)

	* 新增入参：SessionClusterSerialId, ScheduleInterval, EncodeFlag

* [CreateMetaTable](https://cloud.tencent.com/document/api/849/135776)

	* 新增入参：EncodeFlag

* [CreateWorkSpace](https://cloud.tencent.com/document/api/849/100451)

	* 新增入参：Tags

* [DescribeJobDetail](https://cloud.tencent.com/document/api/849/137733)

	* 新增入参：JobInstanceSerialId

* [DescribeJobRuntimeInfo](https://cloud.tencent.com/document/api/849/111554)

	* 新增入参：JobInstanceSerialId

* [FetchSqlGatewayStatementResult](https://cloud.tencent.com/document/api/849/100321)

	* 新增入参：FlinkVersion

	* 新增出参：JobID

* [ModifyJob](https://cloud.tencent.com/document/api/849/75553)

	* 新增入参：ScheduleEnabled, EncodeFlag

* [ModifyWorkSpace](https://cloud.tencent.com/document/api/849/100450)

	* 新增入参：ReplaceTags, DeleteTags

* [RunJobs](https://cloud.tencent.com/document/api/849/52007)

	* 新增出参：JobRunningOrders

* [TriggerJobSavepoint](https://cloud.tencent.com/document/api/849/75095)

	* 新增入参：EncodeFlag


新增数据结构：

* [DeletedTag](https://cloud.tencent.com/document/api/849/52010#DeletedTag)
* [JobRunningOrder](https://cloud.tencent.com/document/api/849/52010#JobRunningOrder)
* [RecentInstance](https://cloud.tencent.com/document/api/849/52010#RecentInstance)

修改数据结构：

* [JobV1](https://cloud.tencent.com/document/api/849/52010#JobV1)

	* 新增成员：SessionName, SessionClusterSerialId, RunningMode, RecentStatuses, JobInstanceCount, ScheduleInterval, NextRunTime, ScheduleEnabled, RecentInstances, SessionClusterStatus

* [StopJobDescription](https://cloud.tencent.com/document/api/849/52010#StopJobDescription)

	* 新增成员：JobInstanceSerialId

* [WorkSpaceSetItem](https://cloud.tencent.com/document/api/849/52010#WorkSpaceSetItem)

	* 新增成员：Tags




## 文字识别(ocr) 版本：2018-11-19

### 第 290 次发布

发布时间：2026-12-25 02:26:53

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [QuestionInfo](https://cloud.tencent.com/document/api/866/33527#QuestionInfo)

	* 新增成员：ExamineeInfo


### 第 289 次发布

发布时间：2026-12-18 02:24:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SubmitMultimodalDocParseJob](https://cloud.tencent.com/document/api/866/139312)

	* 新增入参：MarkdownImageResponseType


### 第 288 次发布

发布时间：2026-12-10 02:31:32

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ChatMultimodalOCR](https://cloud.tencent.com/document/api/866/142127)

修改接口：

* [GenerateVLEmbedding](https://cloud.tencent.com/document/api/866/140548)

	* 新增出参：InputTokensDetails


新增数据结构：

* [Choice](https://cloud.tencent.com/document/api/866/33527#Choice)
* [ChoiceMessage](https://cloud.tencent.com/document/api/866/33527#ChoiceMessage)
* [InputTokensDetailsObject](https://cloud.tencent.com/document/api/866/33527#InputTokensDetailsObject)
* [Message](https://cloud.tencent.com/document/api/866/33527#Message)
* [MessageContent](https://cloud.tencent.com/document/api/866/33527#MessageContent)
* [MessageImageUrl](https://cloud.tencent.com/document/api/866/33527#MessageImageUrl)
* [Usage](https://cloud.tencent.com/document/api/866/33527#Usage)

### 第 287 次发布

发布时间：2026-12-08 03:57:30

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [VerifyBizLicenseEnterprise4](https://cloud.tencent.com/document/api/866/129072)

	* 新增入参：EncryptedBody, Encryption

	* <font color="#dd0000">**修改入参**：</font>CreditCode, EntName, LrName, IdNum


### 第 286 次发布

发布时间：2026-12-04 02:25:28

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [QuestionAnswerAgent](https://cloud.tencent.com/document/api/866/141826)

新增数据结构：

* [QuestionConfig](https://cloud.tencent.com/document/api/866/33527#QuestionConfig)

### 第 285 次发布

发布时间：2026-12-03 02:25:32

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [MultimodalDocParse](https://cloud.tencent.com/document/api/866/133224)

	* 新增出参：FailedPages, SuccessPageNum, FailPageNum

* [RecognizeTableAccurateOCR](https://cloud.tencent.com/document/api/866/86721)

	* 新增入参：EnableTableCellCoord


### 第 284 次发布

发布时间：2026-12-02 02:25:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [QuestionSplitOCR](https://cloud.tencent.com/document/api/866/115930)

	* 新增入参：AllowCrossColumn


### 第 283 次发布

发布时间：2026-11-23 02:23:38

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ResultList](https://cloud.tencent.com/document/api/866/33527#ResultList)

	* 新增成员：Confidence




## 腾讯健康生科智算平台(omics) 版本：2022-11-28

### 第 33 次发布

发布时间：2026-12-16 02:43:58

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [HPCCluster](https://cloud.tencent.com/document/api/1643/89100#HPCCluster)

	* 新增成员：DeleteProtected




## 集团账号管理(organization) 版本：2021-03-31

### 第 65 次发布

发布时间：2026-12-18 02:25:26

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddOrganizationMemberEmail](https://cloud.tencent.com/document/api/850/93333)

	* 新增入参：IsSyncReceiver

* [UpdateOrganizationMemberEmailBind](https://cloud.tencent.com/document/api/850/93331)

	* 新增入参：IsSyncReceiver


### 第 64 次发布

发布时间：2026-11-25 02:20:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeOrganization](https://cloud.tencent.com/document/api/850/67059)

	* 新增出参：MemberPermissionOptions, DefaultPayType


新增数据结构：

* [MemberPermissionOption](https://cloud.tencent.com/document/api/850/67060#MemberPermissionOption)



## 集团账号管理(organization) 版本：2018-12-25



## 云数据库 PostgreSQL(postgres) 版本：2017-03-12

### 第 82 次发布

发布时间：2026-12-29 02:27:12

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstances](https://cloud.tencent.com/document/api/409/56107)

	* 新增入参：TemplateId, DryRun


### 第 81 次发布

发布时间：2026-12-28 02:27:04

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateParameterTemplate](https://cloud.tencent.com/document/api/409/84071)

	* 新增入参：SourceTemplateId, SourceInstanceId, ParamList


修改数据结构：

* [ParamInfo](https://cloud.tencent.com/document/api/409/16778#ParamInfo)

	* 新增成员：SupportFunc, IsFunc, FuncPattern, Func, FuncPatternArgs


### 第 80 次发布

发布时间：2026-12-23 02:30:13

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTasks](https://cloud.tencent.com/document/api/409/116177)

	* 新增入参：TaskType, Status


### 第 79 次发布

发布时间：2026-12-18 02:26:44

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateInstances](https://cloud.tencent.com/document/api/409/56107)

	* <font color="#dd0000">**修改入参**：</font>AdminName, AdminPassword




## 风险识别 RCE(rce) 版本：2026-01-30

### 第 12 次发布

发布时间：2026-12-29 02:28:59

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AssessDeviceRiskPremiumRsp](https://cloud.tencent.com/document/api/1343/134560#AssessDeviceRiskPremiumRsp)

	* 新增成员：ExtraInfo

* [AssessDeviceRiskRsp](https://cloud.tencent.com/document/api/1343/134560#AssessDeviceRiskRsp)

	* 新增成员：ExtraInfo


### 第 11 次发布

发布时间：2026-12-22 02:27:09

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [Activate](https://cloud.tencent.com/document/api/1343/134560#Activate)

修改数据结构：

* [EventDetail](https://cloud.tencent.com/document/api/1343/134560#EventDetail)

	* 新增成员：Activate


### 第 10 次发布

发布时间：2026-11-24 03:19:04

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AssessRisk](https://cloud.tencent.com/document/api/1343/135880)

	* <font color="#dd0000">**修改入参**：</font>EventDetail

* [ReportEvent](https://cloud.tencent.com/document/api/1343/135879)

	* <font color="#dd0000">**修改入参**：</font>EventDetail


修改数据结构：

* [AddFriendEvent](https://cloud.tencent.com/document/api/1343/134560#AddFriendEvent)

	* 新增成员：Cust

* [ChatEvent](https://cloud.tencent.com/document/api/1343/134560#ChatEvent)

	* 新增成员：Cust

* [ModifyGuildEvent](https://cloud.tencent.com/document/api/1343/134560#ModifyGuildEvent)

	* 新增成员：Cust

* [ModifyRoleEvent](https://cloud.tencent.com/document/api/1343/134560#ModifyRoleEvent)

	* 新增成员：Cust




## 风险识别 RCE(rce) 版本：2025-04-25



## 风险识别 RCE(rce) 版本：2020-11-03



## 云数据库Redis(redis) 版本：2018-04-12

### 第 118 次发布

发布时间：2026-12-25 02:31:27

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CloneInstances](https://cloud.tencent.com/document/api/239/89391)

	* 新增入参：CloneCustomAccounts, CustomAccountPasswordMode, CustomAccountPasswordConfigs


新增数据结构：

* [CloneCustomAccountPasswordConfig](https://cloud.tencent.com/document/api/239/20022#CloneCustomAccountPasswordConfig)



## 前端性能监控(rum) 版本：2021-06-22

### 第 63 次发布

发布时间：2026-12-22 02:28:18

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeUserJourneySanKey](https://cloud.tencent.com/document/api/1464/139652)

	* 新增入参：StatsOnly


### 第 62 次发布

发布时间：2026-12-17 02:49:46

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [EventView](https://cloud.tencent.com/document/api/1464/61476#EventView)

	* 新增成员：RawResourceUrl

* [ExplorationEventItem](https://cloud.tencent.com/document/api/1464/61476#ExplorationEventItem)

	* 新增成员：RawResourceUrl


### 第 61 次发布

发布时间：2026-12-08 04:11:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyTDEMApplication](https://cloud.tencent.com/document/api/1464/139647)

	* 新增入参：ApmBindings


新增数据结构：

* [TDEMApmBinding](https://cloud.tencent.com/document/api/1464/61476#TDEMApmBinding)

修改数据结构：

* [ApplicationItem](https://cloud.tencent.com/document/api/1464/61476#ApplicationItem)

	* 新增成员：ApmBindings


### 第 60 次发布

发布时间：2026-12-07 02:47:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTDEMBusinessSystems](https://cloud.tencent.com/document/api/1464/139634)

	* 新增入参：Keyword

* [DescribeTDEMMetricSummary](https://cloud.tencent.com/document/api/1464/139661)

	* 新增出参：MaybeUncollected

* [DescribeTDEMMetricTrend](https://cloud.tencent.com/document/api/1464/139660)

	* 新增出参：MaybeUncollected


### 第 59 次发布

发布时间：2026-12-04 02:31:11

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTDEMDialExecutionDetail](https://cloud.tencent.com/document/api/1464/139928)

	* 新增出参：Os


修改数据结构：

* [DialExecution](https://cloud.tencent.com/document/api/1464/61476#DialExecution)

	* 新增成员：Os

* [DialProbe](https://cloud.tencent.com/document/api/1464/61476#DialProbe)

	* 新增成员：Status


### 第 58 次发布

发布时间：2026-12-02 02:30:54

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ExplorationEventItem](https://cloud.tencent.com/document/api/1464/61476#ExplorationEventItem)

	* 新增成员：Referrer


### 第 57 次发布

发布时间：2026-11-23 02:30:01

本次发布包含了以下内容：

改善已有的文档。

<font color="#dd0000">**删除接口**：</font>

* DescribeRumLogExportV2
* DescribeRumLogExportsV2

修改接口：

* [DescribeRumLogDetailsV2](https://cloud.tencent.com/document/api/1464/131625)

	* 新增入参：Offset, Context

	* 新增出参：Context, ListOver


修改数据结构：

* [Whitelist](https://cloud.tencent.com/document/api/1464/61476#Whitelist)

	* 新增成员：CreateDatetime




## 短信(sms) 版本：2021-01-11

### 第 10 次发布

发布时间：2026-12-14 02:32:33

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [PullSmsSendStatus](https://cloud.tencent.com/document/api/382/52068#PullSmsSendStatus)

	* 新增成员：SubError, SubErrorDesc

* [SendRecord](https://cloud.tencent.com/document/api/382/52068#SendRecord)

	* 新增成员：SubError, SubErrorDesc




## 短信(sms) 版本：2019-07-11

### 第 11 次发布

发布时间：2026-12-14 02:32:22

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [PullSmsSendStatus](https://cloud.tencent.com/document/api/382/38779#PullSmsSendStatus)

	* 新增成员：SubError, SubErrorDesc




## 云数据库 SQL Server(sqlserver) 版本：2018-03-28

### 第 83 次发布

发布时间：2026-12-29 02:33:06

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeLoginEventHistory](https://cloud.tencent.com/document/api/238/143016)
* [DescribeLoginEventStatistics](https://cloud.tencent.com/document/api/238/143015)
* [ModifyDBInstancePasswordPolicy](https://cloud.tencent.com/document/api/238/143014)
* [ModifyLoginStatus](https://cloud.tencent.com/document/api/238/143013)

新增数据结构：

* [LoginEventOverall](https://cloud.tencent.com/document/api/238/19976#LoginEventOverall)
* [LoginEventPerLogin](https://cloud.tencent.com/document/api/238/19976#LoginEventPerLogin)
* [LoginEventRecord](https://cloud.tencent.com/document/api/238/19976#LoginEventRecord)

### 第 82 次发布

发布时间：2026-12-28 02:32:57

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDBInstancesAttribute](https://cloud.tencent.com/document/api/238/90299)

	* 新增出参：PasswordPolicyStatus


修改数据结构：

* [DBInstance](https://cloud.tencent.com/document/api/238/19976#DBInstance)

	* 新增成员：PasswordPolicyStatus

* [SSLConfig](https://cloud.tencent.com/document/api/238/19976#SSLConfig)

	* 新增成员：CertificateSource, CertificateName, SubjectAltName, CertBeginTime


### 第 81 次发布

发布时间：2026-12-18 02:32:40

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [PauseDBInstance](https://cloud.tencent.com/document/api/238/142446)
* [StartDBInstance](https://cloud.tencent.com/document/api/238/142445)



## 凭据管理系统(ssm) 版本：2019-09-23

### 第 22 次发布

发布时间：2026-12-08 04:22:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateProductSecret](https://cloud.tencent.com/document/api/1140/58266)

	* 新增入参：OwnerUin

* [CreateSSHKeyPairSecret](https://cloud.tencent.com/document/api/1140/60331)

	* 新增入参：OwnerUin

* [CreateSecret](https://cloud.tencent.com/document/api/1140/40529)

	* 新增入参：OwnerUin

* [DeleteSecret](https://cloud.tencent.com/document/api/1140/40528)

	* 新增入参：OwnerUin

* [DeleteSecretVersion](https://cloud.tencent.com/document/api/1140/40527)

	* 新增入参：OwnerUin

* [DescribeAsyncRequestInfo](https://cloud.tencent.com/document/api/1140/58265)

	* 新增入参：OwnerUin

* [DescribeRotationDetail](https://cloud.tencent.com/document/api/1140/58264)

	* 新增入参：OwnerUin

* [DescribeRotationHistory](https://cloud.tencent.com/document/api/1140/58263)

	* 新增入参：OwnerUin

* [DescribeSecret](https://cloud.tencent.com/document/api/1140/40526)

	* 新增入参：OwnerUin

	* 新增出参：Owner

* [DisableSecret](https://cloud.tencent.com/document/api/1140/40525)

	* 新增入参：OwnerUin

* [EnableSecret](https://cloud.tencent.com/document/api/1140/40524)

	* 新增入参：OwnerUin

* [GetSSHKeyPairValue](https://cloud.tencent.com/document/api/1140/60330)

	* 新增入参：SecretOwnerAppId

* [ListSecretVersionIds](https://cloud.tencent.com/document/api/1140/40520)

	* 新增入参：OwnerUin

* [ListSecrets](https://cloud.tencent.com/document/api/1140/40519)

	* 新增入参：OwnerUinList

* [PutSecretValue](https://cloud.tencent.com/document/api/1140/40518)

	* 新增入参：OwnerUin

* [RestoreSecret](https://cloud.tencent.com/document/api/1140/40517)

	* 新增入参：OwnerUin

* [RotateProductSecret](https://cloud.tencent.com/document/api/1140/58262)

	* 新增入参：OwnerUin

* [UpdateDescription](https://cloud.tencent.com/document/api/1140/40516)

	* 新增入参：OwnerUin

* [UpdateRotationStatus](https://cloud.tencent.com/document/api/1140/58261)

	* 新增入参：OwnerUin

* [UpdateSecret](https://cloud.tencent.com/document/api/1140/40515)

	* 新增入参：OwnerUin


新增数据结构：

* [SecretAccount](https://cloud.tencent.com/document/api/1140/40530#SecretAccount)

修改数据结构：

* [SecretMetadata](https://cloud.tencent.com/document/api/1140/40530#SecretMetadata)

	* 新增成员：Owner




## 节省计划(svp) 版本：2024-01-25

### 第 8 次发布

发布时间：2026-12-10 02:44:24

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeSavingPlanCoverage](https://cloud.tencent.com/document/api/1761/116854)

	* 新增入参：ProductCode, SubProductCode, RegionId, ActionType


修改数据结构：

* [SavingPlanCoverageDetail](https://cloud.tencent.com/document/api/1761/106543#SavingPlanCoverageDetail)

	* 新增成员：ActionType, ActionName

* [SavingPlanCoverageRate](https://cloud.tencent.com/document/api/1761/106543#SavingPlanCoverageRate)

	* 新增成员：SpCoveredAmount, SpUncoveredAmount




## 腾讯云区块链服务平台 TBaaS(tbaas) 版本：2018-04-16

### 第 23 次发布

发布时间：2026-12-25 02:38:15

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [GetConsortiumMemberAuthData](https://cloud.tencent.com/document/api/663/142857)
* [InviteConsortiumMember](https://cloud.tencent.com/document/api/663/142856)

新增数据结构：

* [AuthData](https://cloud.tencent.com/document/api/663/19466#AuthData)

### 第 22 次发布

发布时间：2026-12-23 02:39:21

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AllocateGrouptoMember](https://cloud.tencent.com/document/api/663/142647)
* [ExportCrossRegionLocalConfigFile](https://cloud.tencent.com/document/api/663/142645)
* [InviteConsortiumMemberJoinFabricChannel](https://cloud.tencent.com/document/api/663/142649)
* [InviteExternalMemberJoinFabricChannel](https://cloud.tencent.com/document/api/663/142648)



## 云开发 CloudBase(tcb) 版本：2018-06-08

### 第 193 次发布

发布时间：2026-12-30 02:39:48

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyEnvAccessControl](https://cloud.tencent.com/document/api/876/141032)

	* 新增入参：SourceNetworks

	* <font color="#dd0000">**修改入参**：</font>Sources


修改数据结构：

* [AccessSourceSetting](https://cloud.tencent.com/document/api/876/34822#AccessSourceSetting)

	* 新增成员：SourceNetworkType

	* <font color="#dd0000">**修改成员**：</font>SourceType


### 第 192 次发布

发布时间：2026-12-25 02:39:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateFunction](https://cloud.tencent.com/document/api/876/137951)

	* 新增入参：InstanceConcurrencyConfig, ProtocolParams, DeadLetterConfig, CfsConfig, IntranetConfig

* [DescribeEnvInfo](https://cloud.tencent.com/document/api/876/140606)

	* 新增出参：EnvInfo

* [GetFunction](https://cloud.tencent.com/document/api/876/137948)

	* 新增出参：Layers, DeadLetterConfig, PublicNetConfig, CfsConfig, ProtocolType, ProtocolParams, InstanceConcurrencyConfig, DnsCache, IntranetConfig

* [UpdateFunctionConfiguration](https://cloud.tencent.com/document/api/876/137946)

	* 新增入参：InstanceConcurrencyConfig, DeadLetterConfig, CfsConfig, ProtocolParams, IntranetConfig, SessionSourceConfig, RequestType


新增数据结构：

* [CfsConfig](https://cloud.tencent.com/document/api/876/34822#CfsConfig)
* [CfsIns](https://cloud.tencent.com/document/api/876/34822#CfsIns)
* [DeadLetterConfig](https://cloud.tencent.com/document/api/876/34822#DeadLetterConfig)
* [EipConfig](https://cloud.tencent.com/document/api/876/34822#EipConfig)
* [EnvInfoInner](https://cloud.tencent.com/document/api/876/34822#EnvInfoInner)
* [InstanceConcurrencyConfig](https://cloud.tencent.com/document/api/876/34822#InstanceConcurrencyConfig)
* [IntranetConfigIn](https://cloud.tencent.com/document/api/876/34822#IntranetConfigIn)
* [IntranetConfigOut](https://cloud.tencent.com/document/api/876/34822#IntranetConfigOut)
* [LayerVersionInfo](https://cloud.tencent.com/document/api/876/34822#LayerVersionInfo)
* [MixNodeConfig](https://cloud.tencent.com/document/api/876/34822#MixNodeConfig)
* [ProtocolParams](https://cloud.tencent.com/document/api/876/34822#ProtocolParams)
* [PublicNetConfig](https://cloud.tencent.com/document/api/876/34822#PublicNetConfig)
* [SessionConfig](https://cloud.tencent.com/document/api/876/34822#SessionConfig)
* [SessionSourceInfo](https://cloud.tencent.com/document/api/876/34822#SessionSourceInfo)
* [WSParams](https://cloud.tencent.com/document/api/876/34822#WSParams)

### 第 191 次发布

发布时间：2026-12-24 02:48:22

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribePGRealtimeSettings](https://cloud.tencent.com/document/api/876/142749)
* [ModifyPGRealtimeSettings](https://cloud.tencent.com/document/api/876/142748)

修改数据结构：

* [FunctionVpcConfig](https://cloud.tencent.com/document/api/876/34822#FunctionVpcConfig)

	* 新增成员：SecurityGroupId


### 第 190 次发布

发布时间：2026-12-18 02:36:19

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AuthConfig](https://cloud.tencent.com/document/api/876/34822#AuthConfig)

	* 新增成员：ExternalGithubClientId, ExternalGithubEnabled, ExternalGithubSecret, ExternalRedirectUrl, JwtExp, MailerSubjectsConfirmation, MailerSubjectsEmailChange, MailerSubjectsInvite, MailerSubjectsMagicLink, MailerSubjectsREAUTHENTICATION, MailerSubjectsRecovery, MailerSubjectsPasswordChangedNotification, MailerSubjectsEmailChangedNotification, MailerSubjectsPhoneChangedNotification, MailerSubjectsIdentityLinkedNotification, MailerSubjectsIdentityUnLinkedNotification, MailerSubjectsMfaFactorEnrolledNotification, MailerSubjectsMfaFactorUnEnrolledNotification, MailerTemplatesConfirmationContent, MailerTemplatesEmailChangeContent, MailerTemplatesInviteContent, MailerTemplatesMagicLinkContent, MailerTemplatesREAUTHENTICATIONContent, MailerTemplatesRecoveryContent, MailerTemplatesPasswordChangedNotificationContent, MailerTemplatesEmailChangedNotificationContent, MailerTemplatesPhoneChangedNotificationContent, MailerTemplatesIdentityLinkedNotificationContent, MailerTemplatesIdentityUnLinkedNotificationContent, MailerTemplatesMfaFactorEnrolledNotificationContent, MailerTemplatesMfaFactorUnEnrolledNotificationContent, MailerNotificationsPasswordChangedEnabled, MailerNotificationsEmailChangedEnabled, MailerNotificationsPhoneChangedEnabled, MailerNotificationsIdentityLinkedEnabled, MailerNotificationsIdentityUnLinkedEnabled, MailerNotificationsMfaFactorEnrolledEnabled, MailerNotificationsMfaFactorUnEnrolledEnabled, MailerUrlPathsConfirmation, MailerUrlPathsEmailChange, MailerUrlPathsInvite, MailerUrlPathsRecovery, PasswordMinLength, PasswordRequiredCharacters, SamlAllowEncryptedAssertions, SamlEnabled, SamlExternalUrl, SecurityCaptchaEnabled, SecurityCaptchaProvider, SecurityCaptchaSecret, SecurityManualLinkingEnabled, SecurityRefreshTokenReuseInterval, SecurityUpdatePwdReAuth, SiteUrl, SmsMaxFrequency

* [AuthUser](https://cloud.tencent.com/document/api/876/34822#AuthUser)

	* 新增成员：ConfirmationSentAt, RecoverySentAt, EmailChangeSentAt, BannedUntil, IsAnonymous, IsSsoUser, LastSignInAt, DeletedAt


### 第 189 次发布

发布时间：2026-12-16 02:58:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCurveData](https://cloud.tencent.com/document/api/876/129258)

	* 新增入参：Resources

	* 新增出参：CurveDataList


新增数据结构：

* [CurveDataItem](https://cloud.tencent.com/document/api/876/34822#CurveDataItem)
* [CurveResource](https://cloud.tencent.com/document/api/876/34822#CurveResource)

### 第 188 次发布

发布时间：2026-12-15 02:38:47

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [CloudAppFilter](https://cloud.tencent.com/document/api/876/34822#CloudAppFilter)

	* 新增成员：DeployTypes


### 第 187 次发布

发布时间：2026-12-14 02:36:39

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeEnvInfo](https://cloud.tencent.com/document/api/876/140606)

	* 新增入参：EnvId


新增数据结构：

* [QpsConfig](https://cloud.tencent.com/document/api/876/34822#QpsConfig)

修改数据结构：

* [EnvBillingInfoItem](https://cloud.tencent.com/document/api/876/34822#EnvBillingInfoItem)

	* 新增成员：EnvQps

* [EnvInfo](https://cloud.tencent.com/document/api/876/34822#EnvInfo)

	* 新增成员：PlatformId

* [FunctionInfo](https://cloud.tencent.com/document/api/876/34822#FunctionInfo)

	* 新增成员：Backend


### 第 186 次发布

发布时间：2026-12-10 02:45:49

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAuthUser](https://cloud.tencent.com/document/api/876/142140)
* [CreateCustomAuthProvider](https://cloud.tencent.com/document/api/876/142139)
* [DeleteAuthUser](https://cloud.tencent.com/document/api/876/142138)
* [DeleteCustomAuthProvider](https://cloud.tencent.com/document/api/876/142137)
* [DescribeAuthConfig](https://cloud.tencent.com/document/api/876/142136)
* [DescribeAuthUser](https://cloud.tencent.com/document/api/876/142135)
* [DescribeAuthUsers](https://cloud.tencent.com/document/api/876/142134)
* [DescribeCustomAuthProvider](https://cloud.tencent.com/document/api/876/142133)
* [DescribeCustomAuthProviders](https://cloud.tencent.com/document/api/876/142132)
* [ModifyAuthConfig](https://cloud.tencent.com/document/api/876/142131)
* [ModifyAuthEmailTemplate](https://cloud.tencent.com/document/api/876/142130)
* [ModifyAuthUser](https://cloud.tencent.com/document/api/876/142129)
* [ModifyCustomAuthProvider](https://cloud.tencent.com/document/api/876/142128)

修改接口：

* [DescribeCreditsUsageDetail](https://cloud.tencent.com/document/api/876/132934)

	* <font color="#dd0000">**修改入参**：</font>Modules

* [DescribePlatformCreditsUsageDetail](https://cloud.tencent.com/document/api/876/138300)

	* <font color="#dd0000">**修改入参**：</font>Modules


新增数据结构：

* [AuthConfig](https://cloud.tencent.com/document/api/876/34822#AuthConfig)
* [AuthIdentity](https://cloud.tencent.com/document/api/876/34822#AuthIdentity)
* [AuthUser](https://cloud.tencent.com/document/api/876/34822#AuthUser)
* [CustomAuthProvider](https://cloud.tencent.com/document/api/876/34822#CustomAuthProvider)
* [CustomSamlProvider](https://cloud.tencent.com/document/api/876/34822#CustomSamlProvider)

### 第 185 次发布

发布时间：2026-12-08 04:26:50

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribePlatformHTTPServiceCachePurgeTask](https://cloud.tencent.com/document/api/876/141918)
* [PurgePlatformHTTPServiceCache](https://cloud.tencent.com/document/api/876/141917)

新增数据结构：

* [HTTPServiceSecurityRule](https://cloud.tencent.com/document/api/876/34822#HTTPServiceSecurityRule)
* [HTTPServiceSecurityRuleCondition](https://cloud.tencent.com/document/api/876/34822#HTTPServiceSecurityRuleCondition)
* [HTTPServiceSecuritySet](https://cloud.tencent.com/document/api/876/34822#HTTPServiceSecuritySet)

修改数据结构：

* [HTTPServiceExtension](https://cloud.tencent.com/document/api/876/34822#HTTPServiceExtension)

	* 新增成员：Security


### 第 184 次发布

发布时间：2026-12-01 02:50:24

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [UpdateFunctionConfiguration](https://cloud.tencent.com/document/api/876/137946)

	* <font color="#dd0000">**删除入参**：</font>EipConfig


### 第 183 次发布

发布时间：2026-11-30 04:30:15

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [VariableFieldRef](https://cloud.tencent.com/document/api/876/34822#VariableFieldRef)
* [VariableValueFrom](https://cloud.tencent.com/document/api/876/34822#VariableValueFrom)

修改数据结构：

* [Variable](https://cloud.tencent.com/document/api/876/34822#Variable)

	* 新增成员：ValueFrom


### 第 182 次发布

发布时间：2026-11-25 02:31:33

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreatePlatformEnv](https://cloud.tencent.com/document/api/876/138302)

	* 新增入参：PGConfig


新增数据结构：

* [PGConfig](https://cloud.tencent.com/document/api/876/34822#PGConfig)

### 第 181 次发布

发布时间：2026-11-24 03:35:44

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [GetFunction](https://cloud.tencent.com/document/api/876/137948)

	* 新增出参：Environment, ClsLogsetId, ClsTopicId, EipConfig

* [ModifyPGInstanceSpec](https://cloud.tencent.com/document/api/876/137349)

	* 新增入参：CpuCores


新增数据结构：

* [EipOutConfig](https://cloud.tencent.com/document/api/876/34822#EipOutConfig)
* [EnvironmentOut](https://cloud.tencent.com/document/api/876/34822#EnvironmentOut)



## 云托管 CloudBase Run(tcbr) 版本：2022-02-17

### 第 34 次发布

发布时间：2026-11-25 02:32:40

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeStableIP](https://cloud.tencent.com/document/api/1243/141320)

### 第 33 次发布

发布时间：2026-11-24 03:38:03

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeStableIPTask](https://cloud.tencent.com/document/api/1243/141279)



## 容器镜像服务(tcr) 版本：2019-09-24

### 第 85 次发布

发布时间：2026-12-08 04:30:38

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ReplicationRule](https://cloud.tencent.com/document/api/1141/41603#ReplicationRule)

	* 新增成员：Enabled


### 第 84 次发布

发布时间：2026-12-07 02:56:19

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ReplicationPolicyInfo](https://cloud.tencent.com/document/api/1141/41603#ReplicationPolicyInfo)

	* 新增成员：Deletion




## 腾讯云数据库 AI 服务(tdai) 版本：2025-07-17

### 第 23 次发布

发布时间：2026-12-31 02:40:57

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Attachments](https://cloud.tencent.com/document/api/1813/123239#Attachments)

	* 新增成员：FileName




## 消息队列 TDMQ(tdmq) 版本：2020-02-17

### 第 182 次发布

发布时间：2026-12-15 02:45:00

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142238)

	* 新增入参：InstanceId, VpcId, SubnetId

	* 新增出参：Status, ErrorMessage, PrometheusEndpointInfo

* [DeleteRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142237)

	* 新增入参：InstanceId, VpcId, SubnetId, VpcEndpoint

	* 新增出参：Message

* [DescribeRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142236)

	* 新增入参：InstanceId

	* 新增出参：Status, ErrorMessage, PrometheusEndpointInfo


### 第 181 次发布

发布时间：2026-12-11 12:07:59

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142238)
* [DeleteRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142237)
* [DescribeRabbitMQPrometheusEndpoint](https://cloud.tencent.com/document/api/1179/142236)

修改接口：

* [CreateRocketMQVipInstance](https://cloud.tencent.com/document/api/1179/95721)

	* 新增入参：BillingFlow, MaxTopicNum, PayMode, RenewFlag

	* <font color="#dd0000">**修改入参**：</font>VpcInfo, ZoneIds, TimeSpan

* [DescribeRocketMQMsg](https://cloud.tencent.com/document/api/1179/91055)

	* 新增出参：DuplicateMessages, DuplicateMessagesCount

* [DescribeRocketMQMsgTrace](https://cloud.tencent.com/document/api/1179/97760)

	* 新增入参：QueryDelayMessage, QueryRetryMessage

* [ExportRocketMQMessageDetail](https://cloud.tencent.com/document/api/1179/103002)

	* 新增入参：QueryRetryMessage, GroupId


新增数据结构：

* [DuplicateMsgItem](https://cloud.tencent.com/document/api/1179/46089#DuplicateMsgItem)
* [RocketMQVpcInfo](https://cloud.tencent.com/document/api/1179/46089#RocketMQVpcInfo)
* [RouterNetworkConnectConfig](https://cloud.tencent.com/document/api/1179/46089#RouterNetworkConnectConfig)

<font color="#dd0000">**删除数据结构**：</font>

* VpcConfig

修改数据结构：

* [PrometheusEndpointInfo](https://cloud.tencent.com/document/api/1179/46089#PrometheusEndpointInfo)

	* <font color="#dd0000">**修改成员**：</font>PrometheusEndpointStatus, VpcPrometheusEndpoint, NodePrometheusAddress, VpcEndpointInfo

* [PulsarProClusterInfo](https://cloud.tencent.com/document/api/1179/46089#PulsarProClusterInfo)

	* 新增成员：PayMode

* [PulsarProClusterSpecInfo](https://cloud.tencent.com/document/api/1179/46089#PulsarProClusterSpecInfo)

	* 新增成员：TopicsPartitionsUsed, TopicsUsed, MaxTopicsUpperBound

* [RocketMQClusterInfo](https://cloud.tencent.com/document/api/1179/46089#RocketMQClusterInfo)

	* 新增成员：PayMode

	* <font color="#dd0000">**修改成员**：</font>Vpcs

* [RocketMQGroupConfig](https://cloud.tencent.com/document/api/1179/46089#RocketMQGroupConfig)

	* 新增成员：TagList

* [RocketMQMsgLog](https://cloud.tencent.com/document/api/1179/46089#RocketMQMsgLog)

	* 新增成员：EnterDeadLetterTime

* [RocketMQRouterRuleInfo](https://cloud.tencent.com/document/api/1179/46089#RocketMQRouterRuleInfo)

	* 新增成员：SourceNetworkConnectConfig, TargetNetworkConnectConfig

* [RocketMQTopicConfig](https://cloud.tencent.com/document/api/1179/46089#RocketMQTopicConfig)

	* 新增成员：TagList

* [RouterRocketMQSource](https://cloud.tencent.com/document/api/1179/46089#RouterRocketMQSource)

	* 新增成员：AliYunServerlessPublicEndpoint, PayloadSql

* [RouterRocketMQTarget](https://cloud.tencent.com/document/api/1179/46089#RouterRocketMQTarget)

	* 新增成员：AliYunServerlessPublicEndpoint

* [RouterTencentMQTTSource](https://cloud.tencent.com/document/api/1179/46089#RouterTencentMQTTSource)

	* 新增成员：PayloadSql

* [RouterTencentRocketMQSource](https://cloud.tencent.com/document/api/1179/46089#RouterTencentRocketMQSource)

	* 新增成员：PayloadSql




## TDSQL(tdmysql) 版本：2021-11-22

### 第 21 次发布

发布时间：2026-12-04 02:43:55

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribePasswordComplexity](https://cloud.tencent.com/document/api/1376/141828)
* [ModifyPasswordComplexity](https://cloud.tencent.com/document/api/1376/141827)

修改接口：

* [CreateDBInstances](https://cloud.tencent.com/document/api/1376/132036)

	* <font color="#dd0000">**修改入参**：</font>Zone

* [DescribeDBInstanceDetail](https://cloud.tencent.com/document/api/1376/132035)

	* 新增出参：OfflineTime, InstanceTotalDisk

* [ExpandInstance](https://cloud.tencent.com/document/api/1376/132033)

	* 新增入参：WaitSwitch

* [ModifyDBInstance](https://cloud.tencent.com/document/api/1376/140650)

	* 新增入参：WaitSwitch

* [ModifyInstanceNetwork](https://cloud.tencent.com/document/api/1376/133013)

	* 新增出参：FlowId

* [UpgradeInstance](https://cloud.tencent.com/document/api/1376/132031)

	* 新增入参：WaitSwitch




## 边缘安全加速平台(teo) 版本：2022-09-01

### 第 181 次发布

发布时间：2026-12-29 02:44:46

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeInferenceServiceInstances](https://cloud.tencent.com/document/api/1552/143017)

修改接口：

* [CreateConfigGroupVersion](https://cloud.tencent.com/document/api/1552/101867)

	* <font color="#dd0000">**修改入参**：</font>Content

* [ImportZoneConfig](https://cloud.tencent.com/document/api/1552/113229)

	* <font color="#dd0000">**修改入参**：</font>Content


新增数据结构：

* [InferenceServiceInstance](https://cloud.tencent.com/document/api/1552/80721#InferenceServiceInstance)

### 第 180 次发布

发布时间：2026-12-17 03:08:37

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CheckResource](https://cloud.tencent.com/document/api/1552/142390)
* [CreateLogStore](https://cloud.tencent.com/document/api/1552/142395)
* [DeleteLogStore](https://cloud.tencent.com/document/api/1552/142393)
* [DescribeLogStores](https://cloud.tencent.com/document/api/1552/142392)
* [ModifyLogStore](https://cloud.tencent.com/document/api/1552/142391)

新增数据结构：

* [LogStore](https://cloud.tencent.com/document/api/1552/80721#LogStore)
* [LogStoreDataSource](https://cloud.tencent.com/document/api/1552/80721#LogStoreDataSource)

### 第 179 次发布

发布时间：2026-12-10 02:53:57

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateRealtimeLogDeliveryTask](https://cloud.tencent.com/document/api/1552/104112)

	* 新增入参：LogStoreDeliveryInfo


新增数据结构：

* [LogStoreDeliveryInfo](https://cloud.tencent.com/document/api/1552/80721#LogStoreDeliveryInfo)

修改数据结构：

* [RealtimeLogDeliveryTask](https://cloud.tencent.com/document/api/1552/80721#RealtimeLogDeliveryTask)

	* 新增成员：LogStoreDeliveryInfo


### 第 178 次发布

发布时间：2026-12-03 02:44:33

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [URLNormalizationParameters](https://cloud.tencent.com/document/api/1552/80721#URLNormalizationParameters)

修改数据结构：

* [ZoneConfig](https://cloud.tencent.com/document/api/1552/80721#ZoneConfig)

	* 新增成员：URLNormalization


### 第 177 次发布

发布时间：2026-11-30 04:46:31

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [InferenceHealthCheckConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceHealthCheckConfig)
* [InferenceProbe](https://cloud.tencent.com/document/api/1552/80721#InferenceProbe)
* [InferenceProbeGRPCConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeGRPCConfig)
* [InferenceProbeHTTPGetConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeHTTPGetConfig)
* [InferenceProbeTCPSocketConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceProbeTCPSocketConfig)

修改数据结构：

* [InferenceContainerConfig](https://cloud.tencent.com/document/api/1552/80721#InferenceContainerConfig)

	* 新增成员：HealthCheckConfig

* [InferenceContainerConfigForModify](https://cloud.tencent.com/document/api/1552/80721#InferenceContainerConfigForModify)

	* 新增成员：HealthCheckConfig

* [InferenceService](https://cloud.tencent.com/document/api/1552/80721#InferenceService)

	* 新增成员：AffinityConfig


### 第 176 次发布

发布时间：2026-11-27 02:39:37

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [HTTPUpstreamTimeoutParameters](https://cloud.tencent.com/document/api/1552/80721#HTTPUpstreamTimeoutParameters)

	* 新增成员：TCPConnectTimeout, KeepaliveTimeout


### 第 175 次发布

发布时间：2026-11-25 02:38:25

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyOriginACL](https://cloud.tencent.com/document/api/1552/120405)

	* 新增入参：L7EnableMode, L4EnableMode


修改数据结构：

* [OriginACLInfo](https://cloud.tencent.com/document/api/1552/80721#OriginACLInfo)

	* 新增成员：L7EnableMode, L4EnableMode

* [WebSecurity](https://cloud.tencent.com/document/api/1552/80721#WebSecurity)

	* <font color="#dd0000">**修改成员**：</font>HostPolicy, Templates


### 第 174 次发布

发布时间：2026-11-24 03:50:22

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateCustomGroup](https://cloud.tencent.com/document/api/1552/141285)
* [DeleteCustomGroup](https://cloud.tencent.com/document/api/1552/141284)
* [DescribeCustomGroup](https://cloud.tencent.com/document/api/1552/141283)
* [DescribeCustomGroupReferences](https://cloud.tencent.com/document/api/1552/141282)
* [DescribeCustomGroups](https://cloud.tencent.com/document/api/1552/141281)
* [ModifyCustomGroup](https://cloud.tencent.com/document/api/1552/141280)

新增数据结构：

* [CustomGroup](https://cloud.tencent.com/document/api/1552/80721#CustomGroup)
* [CustomGroupItem](https://cloud.tencent.com/document/api/1552/80721#CustomGroupItem)
* [CustomGroupReference](https://cloud.tencent.com/document/api/1552/80721#CustomGroupReference)



## 边缘安全加速平台(teo) 版本：2022-01-06



## 高性能计算平台(thpc) 版本：2023-03-21

### 第 48 次发布

发布时间：2026-12-24 03:00:05

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SpaceInfo](https://cloud.tencent.com/document/api/1527/89579#SpaceInfo)

	* 新增成员：SpotTerminationTime


### 第 47 次发布

发布时间：2026-12-02 02:46:56

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [NodeOverview](https://cloud.tencent.com/document/api/1527/89579#NodeOverview)

	* 新增成员：PrivateIp, HealthStatus




## 高性能计算平台(thpc) 版本：2022-04-01



## 高性能计算平台(thpc) 版本：2021-11-09



## TI-ONE 训练平台(tione) 版本：2021-11-11

### 第 160 次发布

发布时间：2026-12-31 02:46:54

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteBillingResourceGroup](https://cloud.tencent.com/document/api/851/143149)
* [DestroyBillingResource](https://cloud.tencent.com/document/api/851/143148)

新增数据结构：

* [FailResource](https://cloud.tencent.com/document/api/851/75051#FailResource)

### 第 159 次发布

发布时间：2026-12-30 02:50:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyNotebook](https://cloud.tencent.com/document/api/851/127303)

	* 新增入参：ExposePortConfig, SystemDiskConfig, IsaacSimConfig, WorkerConfig, ResourceSupplyAttribute, Queues, SchedulePolicy


新增数据结构：

* [NotebookRunRecord](https://cloud.tencent.com/document/api/851/75051#NotebookRunRecord)
* [NotebookSchedulePolicy](https://cloud.tencent.com/document/api/851/75051#NotebookSchedulePolicy)
* [VpcSSHInfo](https://cloud.tencent.com/document/api/851/75051#VpcSSHInfo)
* [Warning](https://cloud.tencent.com/document/api/851/75051#Warning)

修改数据结构：

* [CosPathInfo](https://cloud.tencent.com/document/api/851/75051#CosPathInfo)

	* 新增成员：Zone, VpcId, SubnetId

* [NotebookDetail](https://cloud.tencent.com/document/api/851/75051#NotebookDetail)

	* 新增成员：Warnings, Envs, ExposePortConfig, SystemDiskConfig, TiProjectId, IsaacSimConfig, RunRecords, WorkerConfig, HasWorkerInstance, FailureTitle, FailureInstanceIds, SchedulePolicy, StartScheduleTime, ResourceSupplyAttribute

* [SSHConfig](https://cloud.tencent.com/document/api/851/75051#SSHConfig)

	* 新增成员：VpcSSHInfoList, SSHUserName, IP


### 第 158 次发布

发布时间：2026-12-25 02:49:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateBillingInstanceSemiCheckTask](https://cloud.tencent.com/document/api/851/142669)

	* 新增入参：ResourceGroupId, ChargeType, CVMInstanceIds

	* 新增出参：TaskId

* [CreateBillingPostpaidSWInstances](https://cloud.tencent.com/document/api/851/142668)

	* 新增入参：ResourceGroupId, CVMInstanceIds, ExternalNodes, SpotPaidNodes

	* 新增出参：FailedCVMInstances

* [CreateBillingResourceGroup](https://cloud.tencent.com/document/api/851/142667)

	* 新增入参：SWType, ScheduleStrategy, GpuPackageEnabled, SupervisorUins, ResourceLendingScopes, IsHotBackupResourceGroup, AttachedWorkspaceIds, SpaceEditEnabled, VpcId, SubnetId, ResourceMode, ScheduleStrategyMode, ScheduleStrategyForm

* [DescribeAvailableSWInstances](https://cloud.tencent.com/document/api/851/142664)

	* 新增入参：ResourceGroupId, ChargeType, Marker, Filters, TagFilters

	* 新增出参：Instances, Marker

* [DescribeBillingPermissionResourceGroups](https://cloud.tencent.com/document/api/851/142663)

	* 新增入参：ResourceGroupIds

	* 新增出参：ResourceGroups

* [DescribeBillingResourceGroupAttachedWorkspaces](https://cloud.tencent.com/document/api/851/130953)

	* 新增出参：Workspaces

* [DescribeBillingResourceGroupRunningJobs](https://cloud.tencent.com/document/api/851/142662)

	* 新增入参：ResourceGroupId, Filters, Offset, Limit, Order, OrderField

	* 新增出参：ResourceGroupRunningJobInfos

* [DescribeBillingResourceInstanceStatusStatistic](https://cloud.tencent.com/document/api/851/142661)

	* 新增入参：HistoryInstances

* [DescribeCVMSemiPrecheck](https://cloud.tencent.com/document/api/851/142660)

	* 新增入参：CVMInstanceIds, ResourceGroupId, ChargeType

	* 新增出参：Result

* [ModifyBillingResourceGroup](https://cloud.tencent.com/document/api/851/142659)

	* 新增入参：ScheduleStrategy, GpuPackageEnabled, EnableModels, SpecTemps, PresetResourceSwitch, IsCanModifyPreset, SupervisorUins, ResourceLendingScopes, ReclaimPolicy, SpaceEditEnabled, ScheduleStrategyMode, ScheduleStrategyForm

* [ReleaseBillingPostpaidSWInstances](https://cloud.tencent.com/document/api/851/142650)

	* 新增入参：ResourceGroupId, InstanceIds


新增数据结构：

* [CVMInstanceWithSpec](https://cloud.tencent.com/document/api/851/75051#CVMInstanceWithSpec)
* [ClusterRoomInfo](https://cloud.tencent.com/document/api/851/75051#ClusterRoomInfo)
* [DataDisk](https://cloud.tencent.com/document/api/851/75051#DataDisk)
* [ExternalNode](https://cloud.tencent.com/document/api/851/75051#ExternalNode)
* [FailedPostpaidSWInstance](https://cloud.tencent.com/document/api/851/75051#FailedPostpaidSWInstance)
* [InstanceMarketOptions](https://cloud.tencent.com/document/api/851/75051#InstanceMarketOptions)
* [InternetAccessible](https://cloud.tencent.com/document/api/851/75051#InternetAccessible)
* [JobBrief](https://cloud.tencent.com/document/api/851/75051#JobBrief)
* [LocalDiskType](https://cloud.tencent.com/document/api/851/75051#LocalDiskType)
* [PermissionResourceGroup](https://cloud.tencent.com/document/api/851/75051#PermissionResourceGroup)
* [Placement](https://cloud.tencent.com/document/api/851/75051#Placement)
* [PrecheckResult](https://cloud.tencent.com/document/api/851/75051#PrecheckResult)
* [RejectedInfo](https://cloud.tencent.com/document/api/851/75051#RejectedInfo)
* [ResourceGroupAttachedWorkspace](https://cloud.tencent.com/document/api/851/75051#ResourceGroupAttachedWorkspace)
* [ResourceGroupRunningJobInfo](https://cloud.tencent.com/document/api/851/75051#ResourceGroupRunningJobInfo)
* [ResourceInstanceInfo](https://cloud.tencent.com/document/api/851/75051#ResourceInstanceInfo)
* [ScheduleStrategyForm](https://cloud.tencent.com/document/api/851/75051#ScheduleStrategyForm)
* [SpecTemp](https://cloud.tencent.com/document/api/851/75051#SpecTemp)
* [SpotOptions](https://cloud.tencent.com/document/api/851/75051#SpotOptions)
* [SpotPaidNode](https://cloud.tencent.com/document/api/851/75051#SpotPaidNode)
* [SystemDisk](https://cloud.tencent.com/document/api/851/75051#SystemDisk)
* [VPCInfo](https://cloud.tencent.com/document/api/851/75051#VPCInfo)
* [VirtualPrivateCloud](https://cloud.tencent.com/document/api/851/75051#VirtualPrivateCloud)
* [ZoneInfo](https://cloud.tencent.com/document/api/851/75051#ZoneInfo)

修改数据结构：

* [ResourceGroupJobInfo](https://cloud.tencent.com/document/api/851/75051#ResourceGroupJobInfo)

	* 新增成员：InstanceSet

* [Spec](https://cloud.tencent.com/document/api/851/75051#Spec)

	* 新增成员：Pid, Cpu, Memory, Gpu, GpuMemory, CVMInstanceType, QuotaAllowed, InstanceFamily, LocalDiskTypeList, Quota, SupportedClusterList, AvailableZones, SoldOutReason


### 第 157 次发布

发布时间：2026-12-24 03:00:51

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TrainToolConfig](https://cloud.tencent.com/document/api/851/75051#TrainToolConfig)

	* 新增成员：EnableProfiling

* [TrainingTaskSetItem](https://cloud.tencent.com/document/api/851/75051#TrainingTaskSetItem)

	* 新增成员：LatestInstanceId


### 第 156 次发布

发布时间：2026-12-23 02:51:37

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateBillingInstanceSemiCheckTask](https://cloud.tencent.com/document/api/851/142669)
* [CreateBillingPostpaidSWInstances](https://cloud.tencent.com/document/api/851/142668)
* [CreateBillingResourceGroup](https://cloud.tencent.com/document/api/851/142667)
* [CreateBillingResourceInstance](https://cloud.tencent.com/document/api/851/142666)
* [CreateBillingResourceInstanceHealthCheckTask](https://cloud.tencent.com/document/api/851/142665)
* [DescribeAvailableSWInstances](https://cloud.tencent.com/document/api/851/142664)
* [DescribeBillingPermissionResourceGroups](https://cloud.tencent.com/document/api/851/142663)
* [DescribeBillingResourceGroupRunningJobs](https://cloud.tencent.com/document/api/851/142662)
* [DescribeBillingResourceInstanceStatusStatistic](https://cloud.tencent.com/document/api/851/142661)
* [DescribeCVMSemiPrecheck](https://cloud.tencent.com/document/api/851/142660)
* [ModifyBillingResourceGroup](https://cloud.tencent.com/document/api/851/142659)
* [ModifyBillingResourceGroupAttachedWorkspaces](https://cloud.tencent.com/document/api/851/142658)
* [ModifyBillingResourceGroupContainerNetwork](https://cloud.tencent.com/document/api/851/142657)
* [ModifyBillingResourceGroupEnableModels](https://cloud.tencent.com/document/api/851/142656)
* [ModifyBillingResourceGroupHotBackup](https://cloud.tencent.com/document/api/851/142655)
* [ModifyBillingResourceGroupPresetResource](https://cloud.tencent.com/document/api/851/142654)
* [ModifyBillingResourceGroupQuota](https://cloud.tencent.com/document/api/851/142653)
* [ModifyBillingResourceGroupScheduleStrategy](https://cloud.tencent.com/document/api/851/142652)
* [ModifyBillingResourceGroupSpaceEditEnabled](https://cloud.tencent.com/document/api/851/142651)
* [ReleaseBillingPostpaidSWInstances](https://cloud.tencent.com/document/api/851/142650)

修改接口：

* [CreateNotebook](https://cloud.tencent.com/document/api/851/95658)

	* 新增入参：Envs, ExposePortConfig, SystemDiskConfig, IsaacSimConfig, WorkerConfig


新增数据结构：

* [CBSDisk](https://cloud.tencent.com/document/api/851/75051#CBSDisk)
* [ContainerCidrConfig](https://cloud.tencent.com/document/api/851/75051#ContainerCidrConfig)
* [ContainerNetworkConfig](https://cloud.tencent.com/document/api/851/75051#ContainerNetworkConfig)
* [InstanceStatusStatistic](https://cloud.tencent.com/document/api/851/75051#InstanceStatusStatistic)
* [IsaacSimConfig](https://cloud.tencent.com/document/api/851/75051#IsaacSimConfig)
* [PortElement](https://cloud.tencent.com/document/api/851/75051#PortElement)
* [PreloadFileSource](https://cloud.tencent.com/document/api/851/75051#PreloadFileSource)
* [ResourceGroupJobInfo](https://cloud.tencent.com/document/api/851/75051#ResourceGroupJobInfo)
* [SystemDiskConfig](https://cloud.tencent.com/document/api/851/75051#SystemDiskConfig)
* [TaskResourceInfo](https://cloud.tencent.com/document/api/851/75051#TaskResourceInfo)
* [WorkerConfig](https://cloud.tencent.com/document/api/851/75051#WorkerConfig)
* [WorkspaceBriefInfo](https://cloud.tencent.com/document/api/851/75051#WorkspaceBriefInfo)

修改数据结构：

* [DataConfig](https://cloud.tencent.com/document/api/851/75051#DataConfig)

	* 新增成员：PreloadFileSource, GooseFSxClientClusterId

* [ExposePortConfig](https://cloud.tencent.com/document/api/851/75051#ExposePortConfig)

	* 新增成员：PortElements

* [ImageInfo](https://cloud.tencent.com/document/api/851/75051#ImageInfo)

	* 新增成员：ImageId

* [ResourceConf](https://cloud.tencent.com/document/api/851/75051#ResourceConf)

	* 新增成员：SpecTemplateId

* [SSHConfig](https://cloud.tencent.com/document/api/851/75051#SSHConfig)

	* 新增成员：UserCredentialIdList


### 第 155 次发布

发布时间：2026-12-22 02:45:26

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SmartRouterComponent](https://cloud.tencent.com/document/api/851/75051#SmartRouterComponent)

	* 新增成员：PodInfos


### 第 154 次发布

发布时间：2026-12-18 02:48:14

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SSHConfig](https://cloud.tencent.com/document/api/851/75051#SSHConfig)

	* 新增成员：DisableSharedPublicAccess


### 第 153 次发布

发布时间：2026-12-10 02:57:15

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ResourceReservationConfig](https://cloud.tencent.com/document/api/851/75051#ResourceReservationConfig)

修改数据结构：

* [SchedulePolicy](https://cloud.tencent.com/document/api/851/75051#SchedulePolicy)

	* 新增成员：CrossResourceGroupScheduling, DisableTaskFailureAsRestartTrigger, CheckNodeFailureAsRestartTrigger, ResourceReservationConfig


### 第 152 次发布

发布时间：2026-12-04 02:48:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTrainingTask](https://cloud.tencent.com/document/api/851/117377)

	* 新增入参：SchedulePolicy


修改数据结构：

* [SchedulePolicy](https://cloud.tencent.com/document/api/851/75051#SchedulePolicy)

	* 新增成员：BackOffLimit


### 第 151 次发布

发布时间：2026-12-03 02:47:29

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAggregatedMetricConfig](https://cloud.tencent.com/document/api/851/141773)
* [CreateBaseline](https://cloud.tencent.com/document/api/851/141772)
* [CreateEvaluationCustomSpec](https://cloud.tencent.com/document/api/851/141771)
* [CreateEvaluationDatasetMetrics](https://cloud.tencent.com/document/api/851/141770)
* [CreateEvaluationJudgeTemplate](https://cloud.tencent.com/document/api/851/141769)
* [CreateEvaluationModelInfo](https://cloud.tencent.com/document/api/851/141768)
* [CreateEvaluationSet](https://cloud.tencent.com/document/api/851/141767)
* [CreateEvaluationTemplate](https://cloud.tencent.com/document/api/851/141766)
* [CreateObjectiveEvaluation](https://cloud.tencent.com/document/api/851/141765)
* [CreateObjectiveEvaluationDraft](https://cloud.tencent.com/document/api/851/141764)
* [CreatePerformanceEvaluation](https://cloud.tencent.com/document/api/851/141763)
* [CreateSubjectiveEvaluation](https://cloud.tencent.com/document/api/851/141762)
* [DeleteAggregatedMetricConfig](https://cloud.tencent.com/document/api/851/141761)
* [DeleteBaseline](https://cloud.tencent.com/document/api/851/141760)
* [DeleteEvaluationCustomSpec](https://cloud.tencent.com/document/api/851/141759)
* [DeleteEvaluationJudgeTemplate](https://cloud.tencent.com/document/api/851/141758)
* [DeleteEvaluationModelInfo](https://cloud.tencent.com/document/api/851/141757)
* [DeleteEvaluationSet](https://cloud.tencent.com/document/api/851/141756)
* [DeleteEvaluationTemplate](https://cloud.tencent.com/document/api/851/141755)
* [DeleteObjectiveEvaluation](https://cloud.tencent.com/document/api/851/141754)
* [DeletePerformanceEvaluation](https://cloud.tencent.com/document/api/851/141753)
* [DeleteSubjectiveEvaluation](https://cloud.tencent.com/document/api/851/141752)
* [DeleteUploadedAggregatedMetricsFile](https://cloud.tencent.com/document/api/851/141751)
* [DeleteUploadedDatasetMetricsFile](https://cloud.tencent.com/document/api/851/141750)
* [DescribeAggregatedMetricConfigs](https://cloud.tencent.com/document/api/851/141749)
* [DescribeAggregatedMetricsFilesCredential](https://cloud.tencent.com/document/api/851/141748)
* [DescribeAggregatedMetricsOutputFile](https://cloud.tencent.com/document/api/851/141747)
* [DescribeBaselineComparisonData](https://cloud.tencent.com/document/api/851/141746)
* [DescribeBaselineComparisonOverview](https://cloud.tencent.com/document/api/851/141745)
* [DescribeBaselineList](https://cloud.tencent.com/document/api/851/141744)
* [DescribeComparisonResults](https://cloud.tencent.com/document/api/851/141743)
* [DescribeComparisonsOutputs](https://cloud.tencent.com/document/api/851/141742)
* [DescribeCrossAccountLogHistogram](https://cloud.tencent.com/document/api/851/141741)
* [DescribeCrossAccountLogs](https://cloud.tencent.com/document/api/851/141740)
* [DescribeCrossAccountLogsets](https://cloud.tencent.com/document/api/851/141739)
* [DescribeCrossAccountTopics](https://cloud.tencent.com/document/api/851/141738)
* [DescribeDatasetMetricsFilesCredential](https://cloud.tencent.com/document/api/851/141737)
* [DescribeEvaluationBuiltInDatasets](https://cloud.tencent.com/document/api/851/141736)
* [DescribeEvaluationComparisonContext](https://cloud.tencent.com/document/api/851/141735)
* [DescribeEvaluationComparisonModelList](https://cloud.tencent.com/document/api/851/141734)
* [DescribeEvaluationComparisonResults](https://cloud.tencent.com/document/api/851/141733)
* [DescribeEvaluationCustomSpecList](https://cloud.tencent.com/document/api/851/141732)
* [DescribeEvaluationDatasetMetrics](https://cloud.tencent.com/document/api/851/141731)
* [DescribeEvaluationJudgeAdjustmentAsyncResponse](https://cloud.tencent.com/document/api/851/141730)
* [DescribeEvaluationJudgeAdjustmentAsyncScore](https://cloud.tencent.com/document/api/851/141729)
* [DescribeEvaluationJudgeAdjustmentResponse](https://cloud.tencent.com/document/api/851/141728)
* [DescribeEvaluationJudgeAdjustmentScore](https://cloud.tencent.com/document/api/851/141727)
* [DescribeEvaluationJudgeTemplateContent](https://cloud.tencent.com/document/api/851/141726)
* [DescribeEvaluationJudgeTemplateList](https://cloud.tencent.com/document/api/851/141725)
* [DescribeEvaluationModelInfoList](https://cloud.tencent.com/document/api/851/141724)
* [DescribeEvaluationPathName](https://cloud.tencent.com/document/api/851/141723)
* [DescribeEvaluationSetList](https://cloud.tencent.com/document/api/851/141722)
* [DescribeEvaluationSummaries](https://cloud.tencent.com/document/api/851/141721)
* [DescribeEvaluationTemplateList](https://cloud.tencent.com/document/api/851/141720)
* [DescribeEvaluationsMetrics](https://cloud.tencent.com/document/api/851/141719)
* [DescribeJudgeTemplateHints](https://cloud.tencent.com/document/api/851/141718)
* [DescribeJudgedDatum](https://cloud.tencent.com/document/api/851/141717)
* [DescribeJudgedDatumScoringDetail](https://cloud.tencent.com/document/api/851/141716)
* [DescribeLLMAPIConnectivity](https://cloud.tencent.com/document/api/851/141715)
* [DescribeLatestComparisonEvaluations](https://cloud.tencent.com/document/api/851/141714)
* [DescribeObjectiveEvaluation](https://cloud.tencent.com/document/api/851/141713)
* [DescribeObjectiveEvaluationDraft](https://cloud.tencent.com/document/api/851/141712)
* [DescribeObjectiveEvaluationMetrics](https://cloud.tencent.com/document/api/851/141711)
* [DescribeObjectiveEvaluationOutputs](https://cloud.tencent.com/document/api/851/141710)
* [DescribeObjectiveEvaluationProgress](https://cloud.tencent.com/document/api/851/141709)
* [DescribeObjectiveEvaluationReuseCandidates](https://cloud.tencent.com/document/api/851/141708)
* [DescribeObjectiveEvaluations](https://cloud.tencent.com/document/api/851/141707)
* [DescribePerformanceEvaluation](https://cloud.tencent.com/document/api/851/141706)
* [DescribePerformanceEvaluationList](https://cloud.tencent.com/document/api/851/141705)
* [DescribePerformanceEvaluationMetrics](https://cloud.tencent.com/document/api/851/141704)
* [DescribePerformanceEvaluationOutputs](https://cloud.tencent.com/document/api/851/141703)
* [DescribePerformanceEvaluationReuseCandidates](https://cloud.tencent.com/document/api/851/141702)
* [DescribeScoringDetail](https://cloud.tencent.com/document/api/851/141701)
* [DescribeSubjectiveEvaluation](https://cloud.tencent.com/document/api/851/141700)
* [DescribeSubjectiveEvaluationOutputs](https://cloud.tencent.com/document/api/851/141699)
* [DescribeSubjectiveEvaluationProgress](https://cloud.tencent.com/document/api/851/141698)
* [DescribeSubjectiveEvaluations](https://cloud.tencent.com/document/api/851/141697)
* [DescribeUploadedAggregatedMetricsConfig](https://cloud.tencent.com/document/api/851/141696)
* [DescribeUploadedAggregatedMetricsFiles](https://cloud.tencent.com/document/api/851/141695)
* [DescribeUploadedDatasetMetricsConfig](https://cloud.tencent.com/document/api/851/141694)
* [DescribeUploadedDatasetMetricsFiles](https://cloud.tencent.com/document/api/851/141693)
* [ModifyBaseline](https://cloud.tencent.com/document/api/851/141692)
* [ModifyEvaluationModelInfo](https://cloud.tencent.com/document/api/851/141691)
* [ModifyEvaluationSet](https://cloud.tencent.com/document/api/851/141690)
* [ModifyEvaluationTemplate](https://cloud.tencent.com/document/api/851/141689)
* [ModifyObjectiveEvaluation](https://cloud.tencent.com/document/api/851/141688)
* [ModifyObjectiveEvaluationMetricsWeights](https://cloud.tencent.com/document/api/851/141687)
* [ModifyObjectiveEvaluationName](https://cloud.tencent.com/document/api/851/141686)
* [ModifyObjevalTags](https://cloud.tencent.com/document/api/851/141685)
* [ModifyPerformanceEvaluation](https://cloud.tencent.com/document/api/851/141684)
* [ModifyPerformanceEvaluationConclusionConfig](https://cloud.tencent.com/document/api/851/141683)
* [ModifySubevalTags](https://cloud.tencent.com/document/api/851/141682)
* [ModifySubjectiveEvaluation](https://cloud.tencent.com/document/api/851/141681)
* [ModifySubjectiveEvaluationName](https://cloud.tencent.com/document/api/851/141680)
* [StopObjectiveEvaluation](https://cloud.tencent.com/document/api/851/141679)
* [StopPerformanceEvaluation](https://cloud.tencent.com/document/api/851/141678)
* [StopSubjectiveEvaluation](https://cloud.tencent.com/document/api/851/141677)
* [SubmitEvaluationScore](https://cloud.tencent.com/document/api/851/141676)

新增数据结构：

* [AdjustmentInferenceResult](https://cloud.tencent.com/document/api/851/75051#AdjustmentInferenceResult)
* [AdjustmentJudgeResult](https://cloud.tencent.com/document/api/851/75051#AdjustmentJudgeResult)
* [AggregatedMetric](https://cloud.tencent.com/document/api/851/75051#AggregatedMetric)
* [AggregatedMetricConfig](https://cloud.tencent.com/document/api/851/75051#AggregatedMetricConfig)
* [AuthorizationHTTPHeader](https://cloud.tencent.com/document/api/851/75051#AuthorizationHTTPHeader)
* [Baseline](https://cloud.tencent.com/document/api/851/75051#Baseline)
* [BaselineComparisonBrief](https://cloud.tencent.com/document/api/851/75051#BaselineComparisonBrief)
* [BaselineComparisonEvaluationSetOption](https://cloud.tencent.com/document/api/851/75051#BaselineComparisonEvaluationSetOption)
* [BaselineComparisonMetricOption](https://cloud.tencent.com/document/api/851/75051#BaselineComparisonMetricOption)
* [BaselineComparisonModelSummary](https://cloud.tencent.com/document/api/851/75051#BaselineComparisonModelSummary)
* [BaselineMetric](https://cloud.tencent.com/document/api/851/75051#BaselineMetric)
* [BuiltInEvaluationDataset](https://cloud.tencent.com/document/api/851/75051#BuiltInEvaluationDataset)
* [BuiltInEvaluationDatasetItem](https://cloud.tencent.com/document/api/851/75051#BuiltInEvaluationDatasetItem)
* [CapacityProbingConfig](https://cloud.tencent.com/document/api/851/75051#CapacityProbingConfig)
* [ClsAnonymousInfo](https://cloud.tencent.com/document/api/851/75051#ClsAnonymousInfo)
* [ClsColumn](https://cloud.tencent.com/document/api/851/75051#ClsColumn)
* [ClsConditionInfo](https://cloud.tencent.com/document/api/851/75051#ClsConditionInfo)
* [ClsFilter](https://cloud.tencent.com/document/api/851/75051#ClsFilter)
* [ClsHighLightItem](https://cloud.tencent.com/document/api/851/75051#ClsHighLightItem)
* [ClsHistogramInfo](https://cloud.tencent.com/document/api/851/75051#ClsHistogramInfo)
* [ClsLogInfo](https://cloud.tencent.com/document/api/851/75051#ClsLogInfo)
* [ClsLogItem](https://cloud.tencent.com/document/api/851/75051#ClsLogItem)
* [ClsLogItems](https://cloud.tencent.com/document/api/851/75051#ClsLogItems)
* [ClsLogsetInfo](https://cloud.tencent.com/document/api/851/75051#ClsLogsetInfo)
* [ClsMultiTopicSearchInformation](https://cloud.tencent.com/document/api/851/75051#ClsMultiTopicSearchInformation)
* [ClsSearchLogErrors](https://cloud.tencent.com/document/api/851/75051#ClsSearchLogErrors)
* [ClsSearchLogInfos](https://cloud.tencent.com/document/api/851/75051#ClsSearchLogInfos)
* [ClsSearchLogTopics](https://cloud.tencent.com/document/api/851/75051#ClsSearchLogTopics)
* [ClsTag](https://cloud.tencent.com/document/api/851/75051#ClsTag)
* [ClsTopicExtendInfo](https://cloud.tencent.com/document/api/851/75051#ClsTopicExtendInfo)
* [ClsTopicInfo](https://cloud.tencent.com/document/api/851/75051#ClsTopicInfo)
* [ComparisonCurrentTaskSelection](https://cloud.tencent.com/document/api/851/75051#ComparisonCurrentTaskSelection)
* [ComparisonEvaluationSetKey](https://cloud.tencent.com/document/api/851/75051#ComparisonEvaluationSetKey)
* [ComparisonEvaluationSetOption](https://cloud.tencent.com/document/api/851/75051#ComparisonEvaluationSetOption)
* [ComparisonEvaluationSetResult](https://cloud.tencent.com/document/api/851/75051#ComparisonEvaluationSetResult)
* [ComparisonEvaluationSetSelection](https://cloud.tencent.com/document/api/851/75051#ComparisonEvaluationSetSelection)
* [ComparisonMetricOption](https://cloud.tencent.com/document/api/851/75051#ComparisonMetricOption)
* [ComparisonMetricPoint](https://cloud.tencent.com/document/api/851/75051#ComparisonMetricPoint)
* [ComparisonMetricResult](https://cloud.tencent.com/document/api/851/75051#ComparisonMetricResult)
* [ComparisonModelIdentity](https://cloud.tencent.com/document/api/851/75051#ComparisonModelIdentity)
* [ComparisonModelTemplateSelection](https://cloud.tencent.com/document/api/851/75051#ComparisonModelTemplateSelection)
* [ComparisonModelTemplates](https://cloud.tencent.com/document/api/851/75051#ComparisonModelTemplates)
* [ComparisonTaskGroup](https://cloud.tencent.com/document/api/851/75051#ComparisonTaskGroup)
* [ComparisonTaskOption](https://cloud.tencent.com/document/api/851/75051#ComparisonTaskOption)
* [ComparisonTaskResult](https://cloud.tencent.com/document/api/851/75051#ComparisonTaskResult)
* [ComparisonTaskSelection](https://cloud.tencent.com/document/api/851/75051#ComparisonTaskSelection)
* [ComparisonTemplateBrief](https://cloud.tencent.com/document/api/851/75051#ComparisonTemplateBrief)
* [ConcurrencyTestConfig](https://cloud.tencent.com/document/api/851/75051#ConcurrencyTestConfig)
* [CrossAccountConfig](https://cloud.tencent.com/document/api/851/75051#CrossAccountConfig)
* [DatasetNameWithDatasetMetricsId](https://cloud.tencent.com/document/api/851/75051#DatasetNameWithDatasetMetricsId)
* [DatasetProgress](https://cloud.tencent.com/document/api/851/75051#DatasetProgress)
* [DatasetWithResults](https://cloud.tencent.com/document/api/851/75051#DatasetWithResults)
* [DetailedMetric](https://cloud.tencent.com/document/api/851/75051#DetailedMetric)
* [EvalFilter](https://cloud.tencent.com/document/api/851/75051#EvalFilter)
* [EvalModel](https://cloud.tencent.com/document/api/851/75051#EvalModel)
* [EvalModelInfo](https://cloud.tencent.com/document/api/851/75051#EvalModelInfo)
* [EvaluationCOSCredential](https://cloud.tencent.com/document/api/851/75051#EvaluationCOSCredential)
* [EvaluationComparisonModelSummary](https://cloud.tencent.com/document/api/851/75051#EvaluationComparisonModelSummary)
* [EvaluationCountByDataset](https://cloud.tencent.com/document/api/851/75051#EvaluationCountByDataset)
* [EvaluationCustomSpec](https://cloud.tencent.com/document/api/851/75051#EvaluationCustomSpec)
* [EvaluationDatasetCategoryEntry](https://cloud.tencent.com/document/api/851/75051#EvaluationDatasetCategoryEntry)
* [EvaluationDatasetDetailedStatus](https://cloud.tencent.com/document/api/851/75051#EvaluationDatasetDetailedStatus)
* [EvaluationEventAttachment](https://cloud.tencent.com/document/api/851/75051#EvaluationEventAttachment)
* [EvaluationFile](https://cloud.tencent.com/document/api/851/75051#EvaluationFile)
* [EvaluationFrameworkEnv](https://cloud.tencent.com/document/api/851/75051#EvaluationFrameworkEnv)
* [EvaluationMetricConfig](https://cloud.tencent.com/document/api/851/75051#EvaluationMetricConfig)
* [EvaluationModelDetailedStatus](https://cloud.tencent.com/document/api/851/75051#EvaluationModelDetailedStatus)
* [EvaluationModelMetrics](https://cloud.tencent.com/document/api/851/75051#EvaluationModelMetrics)
* [EvaluationModelServiceEnv](https://cloud.tencent.com/document/api/851/75051#EvaluationModelServiceEnv)
* [EvaluationModelSupplierBrief](https://cloud.tencent.com/document/api/851/75051#EvaluationModelSupplierBrief)
* [EvaluationModelView](https://cloud.tencent.com/document/api/851/75051#EvaluationModelView)
* [EvaluationMountSpec](https://cloud.tencent.com/document/api/851/75051#EvaluationMountSpec)
* [EvaluationOutput](https://cloud.tencent.com/document/api/851/75051#EvaluationOutput)
* [EvaluationResource](https://cloud.tencent.com/document/api/851/75051#EvaluationResource)
* [EvaluationSet](https://cloud.tencent.com/document/api/851/75051#EvaluationSet)
* [EvaluationSetBaseline](https://cloud.tencent.com/document/api/851/75051#EvaluationSetBaseline)
* [EvaluationSetReference](https://cloud.tencent.com/document/api/851/75051#EvaluationSetReference)
* [EvaluationStoppingCondition](https://cloud.tencent.com/document/api/851/75051#EvaluationStoppingCondition)
* [EvaluationSummary](https://cloud.tencent.com/document/api/851/75051#EvaluationSummary)
* [EvaluationTaskStatistics](https://cloud.tencent.com/document/api/851/75051#EvaluationTaskStatistics)
* [EvaluationTemplate](https://cloud.tencent.com/document/api/851/75051#EvaluationTemplate)
* [ExecutionRecord](https://cloud.tencent.com/document/api/851/75051#ExecutionRecord)
* [InferredResultsAsModel](https://cloud.tencent.com/document/api/851/75051#InferredResultsAsModel)
* [JudgeModel](https://cloud.tencent.com/document/api/851/75051#JudgeModel)
* [JudgeModelDetail](https://cloud.tencent.com/document/api/851/75051#JudgeModelDetail)
* [JudgeTemplateHint](https://cloud.tencent.com/document/api/851/75051#JudgeTemplateHint)
* [JudgeTemplateInfo](https://cloud.tencent.com/document/api/851/75051#JudgeTemplateInfo)
* [JudgedDetail](https://cloud.tencent.com/document/api/851/75051#JudgedDetail)
* [JudgedMetric](https://cloud.tencent.com/document/api/851/75051#JudgedMetric)
* [JudgedMetricAndWeight](https://cloud.tencent.com/document/api/851/75051#JudgedMetricAndWeight)
* [LogParam](https://cloud.tencent.com/document/api/851/75051#LogParam)
* [LogPullConfig](https://cloud.tencent.com/document/api/851/75051#LogPullConfig)
* [LogReplayConfig](https://cloud.tencent.com/document/api/851/75051#LogReplayConfig)
* [MetricConcurrencyConfig](https://cloud.tencent.com/document/api/851/75051#MetricConcurrencyConfig)
* [MetricIntro](https://cloud.tencent.com/document/api/851/75051#MetricIntro)
* [MetricScoreRange](https://cloud.tencent.com/document/api/851/75051#MetricScoreRange)
* [MetricsReuseSpec](https://cloud.tencent.com/document/api/851/75051#MetricsReuseSpec)
* [ModelDatasetMetrics](https://cloud.tencent.com/document/api/851/75051#ModelDatasetMetrics)
* [ModelMetricConclusionConfig](https://cloud.tencent.com/document/api/851/75051#ModelMetricConclusionConfig)
* [ModelMetrics](https://cloud.tencent.com/document/api/851/75051#ModelMetrics)
* [ModelPerfConfig](https://cloud.tencent.com/document/api/851/75051#ModelPerfConfig)
* [ModelProgress](https://cloud.tencent.com/document/api/851/75051#ModelProgress)
* [ModelServiceAPIInfo](https://cloud.tencent.com/document/api/851/75051#ModelServiceAPIInfo)
* [ObjectiveEvaluation](https://cloud.tencent.com/document/api/851/75051#ObjectiveEvaluation)
* [ObjectiveEvaluationReuseCandidate](https://cloud.tencent.com/document/api/851/75051#ObjectiveEvaluationReuseCandidate)
* [ObjectiveMetric](https://cloud.tencent.com/document/api/851/75051#ObjectiveMetric)
* [ObjevalCompMetric](https://cloud.tencent.com/document/api/851/75051#ObjevalCompMetric)
* [ObjevalCompResult](https://cloud.tencent.com/document/api/851/75051#ObjevalCompResult)
* [ObjevalEvent](https://cloud.tencent.com/document/api/851/75051#ObjevalEvent)
* [PerformanceConfigMetrics](https://cloud.tencent.com/document/api/851/75051#PerformanceConfigMetrics)
* [PerformanceEvaluation](https://cloud.tencent.com/document/api/851/75051#PerformanceEvaluation)
* [PerformanceEvaluationConfig](https://cloud.tencent.com/document/api/851/75051#PerformanceEvaluationConfig)
* [PerformanceEvaluationMetricGroup](https://cloud.tencent.com/document/api/851/75051#PerformanceEvaluationMetricGroup)
* [PerformanceEvaluationReuseCandidate](https://cloud.tencent.com/document/api/851/75051#PerformanceEvaluationReuseCandidate)
* [PerformanceModelMetrics](https://cloud.tencent.com/document/api/851/75051#PerformanceModelMetrics)
* [PerformanceStageMetrics](https://cloud.tencent.com/document/api/851/75051#PerformanceStageMetrics)
* [PerformanceTimeSeriesPoint](https://cloud.tencent.com/document/api/851/75051#PerformanceTimeSeriesPoint)
* [PipelineDetailedResults](https://cloud.tencent.com/document/api/851/75051#PipelineDetailedResults)
* [PipelineItem](https://cloud.tencent.com/document/api/851/75051#PipelineItem)
* [PipelineItemResult](https://cloud.tencent.com/document/api/851/75051#PipelineItemResult)
* [PostProcessDetail](https://cloud.tencent.com/document/api/851/75051#PostProcessDetail)
* [PreProcessDetail](https://cloud.tencent.com/document/api/851/75051#PreProcessDetail)
* [PublicAlgo](https://cloud.tencent.com/document/api/851/75051#PublicAlgo)
* [ReplayComparison](https://cloud.tencent.com/document/api/851/75051#ReplayComparison)
* [ResponseScore](https://cloud.tencent.com/document/api/851/75051#ResponseScore)
* [ScoreInfo](https://cloud.tencent.com/document/api/851/75051#ScoreInfo)
* [ScoringInput](https://cloud.tencent.com/document/api/851/75051#ScoringInput)
* [SimpleCFSConfig](https://cloud.tencent.com/document/api/851/75051#SimpleCFSConfig)
* [StoppingConditionItem](https://cloud.tencent.com/document/api/851/75051#StoppingConditionItem)
* [SubevalCompMetric](https://cloud.tencent.com/document/api/851/75051#SubevalCompMetric)
* [SubevalCompResult](https://cloud.tencent.com/document/api/851/75051#SubevalCompResult)
* [SubjectiveEvaluation](https://cloud.tencent.com/document/api/851/75051#SubjectiveEvaluation)
* [SubjectiveEvaluationEvent](https://cloud.tencent.com/document/api/851/75051#SubjectiveEvaluationEvent)
* [SubjectiveMetric](https://cloud.tencent.com/document/api/851/75051#SubjectiveMetric)
* [Supplier](https://cloud.tencent.com/document/api/851/75051#Supplier)
* [ThirdPartyAPIInfo](https://cloud.tencent.com/document/api/851/75051#ThirdPartyAPIInfo)
* [UserLogConfig](https://cloud.tencent.com/document/api/851/75051#UserLogConfig)
* [WarmupConfig](https://cloud.tencent.com/document/api/851/75051#WarmupConfig)
* [WarmupDataset](https://cloud.tencent.com/document/api/851/75051#WarmupDataset)
* [WeightOfMetric](https://cloud.tencent.com/document/api/851/75051#WeightOfMetric)
* [WeightsOfDataset](https://cloud.tencent.com/document/api/851/75051#WeightsOfDataset)
* [WhichModel](https://cloud.tencent.com/document/api/851/75051#WhichModel)

### 第 150 次发布

发布时间：2026-12-02 02:47:35

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [CosPathInfo](https://cloud.tencent.com/document/api/851/75051#CosPathInfo)

	* 新增成员：MountParams


### 第 149 次发布

发布时间：2026-11-25 02:41:23

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyTrainingTaskSchedulingPolicy](https://cloud.tencent.com/document/api/851/141321)

新增数据结构：

* [SchedulePolicy](https://cloud.tencent.com/document/api/851/75051#SchedulePolicy)



## TI-ONE 训练平台(tione) 版本：2019-10-22



## 容器服务(tke) 版本：2022-05-01

### 第 34 次发布

发布时间：2026-11-23 02:49:21

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [RegistryConfig](https://cloud.tencent.com/document/api/457/103206#RegistryConfig)
* [RegistryMirror](https://cloud.tencent.com/document/api/457/103206#RegistryMirror)

修改数据结构：

* [CreateNativeNodePoolParam](https://cloud.tencent.com/document/api/457/103206#CreateNativeNodePoolParam)

	* 新增成员：Registry

* [UpdateNativeNodePoolParam](https://cloud.tencent.com/document/api/457/103206#UpdateNativeNodePoolParam)

	* 新增成员：Registry




## 容器服务(tke) 版本：2018-05-25

### 第 245 次发布

发布时间：2026-12-29 02:49:45

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [SyncClusterSecurityGroupVpcCIDRs](https://cloud.tencent.com/document/api/457/143018)

### 第 244 次发布

发布时间：2026-12-23 02:53:56

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [Cluster](https://cloud.tencent.com/document/api/457/31866#Cluster)

	* 新增成员：MasterUSG, ClbId


### 第 243 次发布

发布时间：2026-12-15 02:52:29

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateImageCache](https://cloud.tencent.com/document/api/457/70861)

	* 新增入参：ImageCacheSizeRange

* [UpdateImageCache](https://cloud.tencent.com/document/api/457/70857)

	* 新增入参：ImageCacheSizeRange


新增数据结构：

* [ImageCacheSizeRange](https://cloud.tencent.com/document/api/457/31866#ImageCacheSizeRange)

修改数据结构：

* [ImageCache](https://cloud.tencent.com/document/api/457/31866#ImageCache)

	* 新增成员：ImageCacheSizeRange, SnapshotDiskSize, SnapshotUsedSizeMiB


### 第 242 次发布

发布时间：2026-11-26 03:09:30

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [ClusterExternalConfig](https://cloud.tencent.com/document/api/457/31866#ClusterExternalConfig)

	* 新增成员：ProxyCLBMode




## 文本内容安全(tms) 版本：2020-12-29

### 第 19 次发布

发布时间：2026-12-22 02:49:35

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [TextModeration](https://cloud.tencent.com/document/api/1124/51860)


修改数据结构：

* [User](https://cloud.tencent.com/document/api/1124/51861#User)




## 文本内容安全(tms) 版本：2020-07-13



## TokenHub(tokenhub) 版本：2026-03-22

### 第 36 次发布

发布时间：2027-01-01 02:53:20

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTokenPlanPersonalPackage](https://cloud.tencent.com/document/api/1823/140967)

	* 新增出参：CacheWrite5mToken, CacheWrite1hToken


### 第 35 次发布

发布时间：2026-12-25 02:54:17

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeModelQuota](https://cloud.tencent.com/document/api/1823/136110)

	* 新增出参：FlexEnabled, FlexTpmLimit


修改数据结构：

* [ApiKeyDetail](https://cloud.tencent.com/document/api/1823/132279#ApiKeyDetail)

	* 新增成员：WorkspaceId

* [QuotaInfo](https://cloud.tencent.com/document/api/1823/132279#QuotaInfo)

	* 新增成员：MonthStartDay


### 第 34 次发布

发布时间：2026-12-24 03:05:51

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TokenPlanApiKeyInfo](https://cloud.tencent.com/document/api/1823/132279#TokenPlanApiKeyInfo)

	* 新增成员：IpWhitelist, OverageEnabled


### 第 33 次发布

发布时间：2026-12-21 02:51:23

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateLogUsageDetailExport](https://cloud.tencent.com/document/api/1823/142501)

### 第 32 次发布

发布时间：2026-12-18 02:52:39

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTokenPlan](https://cloud.tencent.com/document/api/1823/132270)

	* 新增出参：DowngradeSpec, SpecRuleStatus, SpecChargeMin, SpecChargeStep


新增数据结构：

* [TokenPlanDowngradeSpec](https://cloud.tencent.com/document/api/1823/132279#TokenPlanDowngradeSpec)

### 第 31 次发布

发布时间：2026-12-07 03:11:04

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [UsageDetailItem](https://cloud.tencent.com/document/api/1823/132279#UsageDetailItem)

	* 新增成员：Protocol, SessionId, CacheWrite5mQuota, CacheWrite1hQuota, CacheWrite5mToken, CacheWrite1hToken


### 第 30 次发布

发布时间：2026-12-01 03:06:00

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeModelCapabilityList](https://cloud.tencent.com/document/api/1823/141602)

修改接口：

* [CreateEndpoint](https://cloud.tencent.com/document/api/1823/134036)

	* 新增入参：ServiceType


新增数据结构：

* [ModelCapability](https://cloud.tencent.com/document/api/1823/132279#ModelCapability)

### 第 29 次发布

发布时间：2026-11-25 02:45:06

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTokenPlanApiKeys](https://cloud.tencent.com/document/api/1823/132278)

	* 新增入参：IpWhitelist, OverageEnabled

* [ModifyTokenPlanApiKey](https://cloud.tencent.com/document/api/1823/132273)

	* 新增入参：IpWhitelist


修改数据结构：

* [EndpointDetail](https://cloud.tencent.com/document/api/1823/132279#EndpointDetail)

	* 新增成员：WorkspaceId, OriginEndpointId, NightDiscountEnabled

* [ModelEndpointView](https://cloud.tencent.com/document/api/1823/132279#ModelEndpointView)

	* 新增成员：ModelChargeUnit, ModelImage, OfflineAt, DiscontinuedAt, NightDiscountEnabled

* [TokenPlanApiKeyListItem](https://cloud.tencent.com/document/api/1823/132279#TokenPlanApiKeyListItem)

	* 新增成员：IpWhitelist, OverageEnabled




## 消息队列 RabbitMQ Serverless 版(trabbit) 版本：2023-04-18

### 第 9 次发布

发布时间：2026-12-03 02:52:41

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeRabbitMQServerlessQueueDetail](https://cloud.tencent.com/document/api/1495/116133)

	* 新增出参：ConsumerTimeout

* [ModifyRabbitMQServerlessQueue](https://cloud.tencent.com/document/api/1495/116127)

	* 新增入参：DeliveryLimit, ConsumerTimeout


修改数据结构：

* [RabbitMQClusterInfo](https://cloud.tencent.com/document/api/1495/116155#RabbitMQClusterInfo)

	* 新增成员：StoreEncryptEnabled, KmsKeyId

* [RabbitMQServerlessAccessInfo](https://cloud.tencent.com/document/api/1495/116155#RabbitMQServerlessAccessInfo)

	* 新增成员：TlsPublicClbId, TlsPublicAccessEndpoint, TlsPublicDataStreamStatus

* [RabbitMQServerlessInstance](https://cloud.tencent.com/document/api/1495/116155#RabbitMQServerlessInstance)

	* 新增成员：TlsPublicAccessEndpoint




## 消息队列 RocketMQ 版(trocket) 版本：2023-03-08

### 第 60 次发布

发布时间：2026-12-10 03:02:36

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateConsumerGroup](https://cloud.tencent.com/document/api/1493/97943)

	* 新增入参：LiteSubWildcard, LiteSubModel

* [DescribeConsumerGroup](https://cloud.tencent.com/document/api/1493/97941)

	* 新增出参：UpdateTime, LiteSubWildcard, LiteSubModel

* [DescribeMessage](https://cloud.tencent.com/document/api/1493/114594)

	* 新增出参：DuplicateMessagesCount, DuplicateMessages

* [DescribeTopic](https://cloud.tencent.com/document/api/1493/97945)

	* 新增出参：UpdateTime


新增数据结构：

* [DuplicateMessageItem](https://cloud.tencent.com/document/api/1493/96031#DuplicateMessageItem)
* [ResourcePermVo](https://cloud.tencent.com/document/api/1493/96031#ResourcePermVo)

修改数据结构：

* [ConsumeGroupItem](https://cloud.tencent.com/document/api/1493/96031#ConsumeGroupItem)

	* 新增成员：UpdateTime, LiteSubModel, LiteSubWildcard

* [ConsumerClient](https://cloud.tencent.com/document/api/1493/96031#ConsumerClient)

	* 新增成员：ConsumerLabel

* [MessageItem](https://cloud.tencent.com/document/api/1493/96031#MessageItem)

	* 新增成员：EnterDeadLetterTime

* [RoleItem](https://cloud.tencent.com/document/api/1493/96031#RoleItem)

	* 新增成员：TopicPerm, GroupPerm

* [TopicItem](https://cloud.tencent.com/document/api/1493/96031#TopicItem)

	* 新增成员：CreateTime, UpdateTime




## 实时互动-工业能源版(trro) 版本：2022-03-25

### 第 17 次发布

发布时间：2026-12-08 05:02:53

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeAnnotationJobs](https://cloud.tencent.com/document/api/1584/137344)

	* 新增入参：JobIds


修改数据结构：

* [ProcessParams](https://cloud.tencent.com/document/api/1584/89828#ProcessParams)

	* 新增成员：OutputList




## 实时音视频(trtc) 版本：2019-07-22

### 第 167 次发布

发布时间：2026-12-30 02:57:12

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateVoiceConversation](https://cloud.tencent.com/document/api/647/140624)

	* 新增入参：ADPConfig

* [ModifyVoiceConversation](https://cloud.tencent.com/document/api/647/140621)

	* 新增入参：ADPConfig


新增数据结构：

* [VoiceConversationADPConfig](https://cloud.tencent.com/document/api/647/44055#VoiceConversationADPConfig)

### 第 166 次发布

发布时间：2026-12-29 02:54:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AsyncTextToSpeech](https://cloud.tencent.com/document/api/647/130582)

	* 新增入参：TextNormMode

* [TextToSpeech](https://cloud.tencent.com/document/api/647/122475)

	* 新增入参：TextNormMode

* [TextToSpeechSSE](https://cloud.tencent.com/document/api/647/122474)

	* 新增入参：TextNormMode


### 第 165 次发布

发布时间：2026-12-17 03:20:36

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateImageModerationSync](https://cloud.tencent.com/document/api/647/142396)

修改数据结构：

* [AsrParam](https://cloud.tencent.com/document/api/647/44055#AsrParam)

	* 新增成员：ModelType, AsrExtendParams


### 第 164 次发布

发布时间：2026-12-10 03:04:06

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [TextToSpeech](https://cloud.tencent.com/document/api/647/122475)

	* 新增出参：ExtraInfo


### 第 163 次发布

发布时间：2026-11-30 05:06:52

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [VoiceDesign](https://cloud.tencent.com/document/api/647/141521)

新增数据结构：

* [PreviewVoiceItem](https://cloud.tencent.com/document/api/647/44055#PreviewVoiceItem)

### 第 162 次发布

发布时间：2026-11-27 02:48:10

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [TTSParam](https://cloud.tencent.com/document/api/647/44055#TTSParam)

	* 新增成员：ExtraParams


### 第 161 次发布

发布时间：2026-11-26 03:15:24

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AsyncTextToSpeech](https://cloud.tencent.com/document/api/647/130582)

	* 新增入参：TextSegments

	* 新增出参：CurrentTaskCount, MaxTaskCount

* [DescribeAsyncTextToSpeech](https://cloud.tencent.com/document/api/647/130581)

	* 新增出参：SegmentResults


新增数据结构：

* [AsyncTTSSegmentResult](https://cloud.tencent.com/document/api/647/44055#AsyncTTSSegmentResult)
* [AsyncTTSTextSegment](https://cloud.tencent.com/document/api/647/44055#AsyncTTSTextSegment)

### 第 160 次发布

发布时间：2026-11-25 02:47:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeFinanceCloudRoomUsage](https://cloud.tencent.com/document/api/647/141145)

	* 新增出参：Data


### 第 159 次发布

发布时间：2026-11-23 02:51:38

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [VoiceClone](https://cloud.tencent.com/document/api/647/122473)

	* 新增入参：PreviewText

	* 新增出参：PreviewUrl




## TSF-Polaris&ZK&网关(tse) 版本：2020-12-07

### 第 125 次发布

发布时间：2026-12-31 02:54:25

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCloudNativeAPIGatewayRoutes](https://cloud.tencent.com/document/api/1364/94842)

	* 新增入参：RouteNameOrID


### 第 124 次发布

发布时间：2026-12-30 02:58:09

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [HostCertStatus](https://cloud.tencent.com/document/api/1364/54942#HostCertStatus)

修改数据结构：

* [CloudNativeAPIGatewayConfig](https://cloud.tencent.com/document/api/1364/54942#CloudNativeAPIGatewayConfig)

	* 新增成员：ForceHTTPSRedirect, ForceHTTPSRedirectTaskStatus, ForceHTTPSRedirectConfigurable, CloudFirewallEndPointId, CloudFirewallEndPointServiceId, LoadBalancerType, LoadBalancerTypeEditable

* [KongRoutePreview](https://cloud.tencent.com/document/api/1364/54942#KongRoutePreview)

	* 新增成员：HostCerts, BreakerBadge

* [KongServicePreview](https://cloud.tencent.com/document/api/1364/54942#KongServicePreview)

	* 新增成员：BreakerBadge, FallbackTargetBadge

* [KongUpstreamInfo](https://cloud.tencent.com/document/api/1364/54942#KongUpstreamInfo)

	* 新增成员：HashOn, HashOnHeader, HashOnCookie, HashOnCookiePath, Slots


### 第 123 次发布

发布时间：2026-12-10 03:05:03

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [AddCloudNativeAPIGatewayConsumerGroupAuth](https://cloud.tencent.com/document/api/1364/131972)

	* 新增入参：ModelScopes

* [CreateCloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1364/131967)

	* 新增入参：CustomProviderId

* [CreateCloudNativeAPIGatewaySecretKey](https://cloud.tencent.com/document/api/1364/131966)

	* 新增入参：Validity

* [ModifyCloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1364/131946)

	* 新增入参：CustomProviderId


修改数据结构：

* [CloudNativeAPIGatewayLLMModelService](https://cloud.tencent.com/document/api/1364/54942#CloudNativeAPIGatewayLLMModelService)

	* 新增成员：CustomProviderId

* [NetworkAccessControl](https://cloud.tencent.com/document/api/1364/54942#NetworkAccessControl)

	* 新增成员：AccessControlSource, GlobalConfigId, ConfigName, ConfigType, SyncStatus, SyncMessage


### 第 122 次发布

发布时间：2026-12-09 04:10:08

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [AIGWAISourceProbeInfo](https://cloud.tencent.com/document/api/1364/54942#AIGWAISourceProbeInfo)
* [AIGWAllowedModel](https://cloud.tencent.com/document/api/1364/54942#AIGWAllowedModel)
* [AIGWAutoRouteConfig](https://cloud.tencent.com/document/api/1364/54942#AIGWAutoRouteConfig)
* [AIGWAutoRouteRule](https://cloud.tencent.com/document/api/1364/54942#AIGWAutoRouteRule)
* [AIGWIntentRouteTarget](https://cloud.tencent.com/document/api/1364/54942#AIGWIntentRouteTarget)
* [AIGWModelTimeWindow](https://cloud.tencent.com/document/api/1364/54942#AIGWModelTimeWindow)
* [AIGWRouteSessionAffinityConfig](https://cloud.tencent.com/document/api/1364/54942#AIGWRouteSessionAffinityConfig)
* [AIGWTimeWindowConfig](https://cloud.tencent.com/document/api/1364/54942#AIGWTimeWindowConfig)
* [AIGWTimeWindowRule](https://cloud.tencent.com/document/api/1364/54942#AIGWTimeWindowRule)
* [APIKeyValidity](https://cloud.tencent.com/document/api/1364/54942#APIKeyValidity)

修改数据结构：

* [AIGWAuthModelScopeItem](https://cloud.tencent.com/document/api/1364/54942#AIGWAuthModelScopeItem)

	* 新增成员：EffectiveAllowedModels

* [AIGWConsumerModelScope](https://cloud.tencent.com/document/api/1364/54942#AIGWConsumerModelScope)

	* 新增成员：AllowedModels

* [AIGWIntentRouteRule](https://cloud.tencent.com/document/api/1364/54942#AIGWIntentRouteRule)

	* 新增成员：Target

* [AIGWModelScope](https://cloud.tencent.com/document/api/1364/54942#AIGWModelScope)

	* 新增成员：AllowedModels, TimeWindow, ModelTimeWindows

* [AutoSecretKey](https://cloud.tencent.com/document/api/1364/54942#AutoSecretKey)

	* 新增成员：Validity

* [CNAPIGwConsumer](https://cloud.tencent.com/document/api/1364/54942#CNAPIGwConsumer)

	* 新增成员：DisplayName, UserName, Status, Origin, SyncSourceId, ExternalId, ModelScope, EffectiveAllowedModels, ConsumerInheritModelScope

* [CNAPIGwConsumerGroup](https://cloud.tencent.com/document/api/1364/54942#CNAPIGwConsumerGroup)

	* 新增成员：ExternalId, ModelScope, EffectiveAllowedModels

* [CNAPIGwCreateCommonResult](https://cloud.tencent.com/document/api/1364/54942#CNAPIGwCreateCommonResult)

	* 新增成员：Probe

* [CNAPIGwSecretKey](https://cloud.tencent.com/document/api/1364/54942#CNAPIGwSecretKey)

	* 新增成员：ExpireTime, ExpireDate, ExpireTimeZone, ReminderDays, ExpireVersion, ExpirationStatus, ExpirationSyncStatus, DisableReason, RecoveryTime, CanRevealSecretValue

* [CNAPIGwSecretKeyList](https://cloud.tencent.com/document/api/1364/54942#CNAPIGwSecretKeyList)

	* 新增成员：ExpiringSoonCount

* [CloudNativeAPIGatewayLLMModelServiceRoute](https://cloud.tencent.com/document/api/1364/54942#CloudNativeAPIGatewayLLMModelServiceRoute)

	* 新增成员：RouteSessionAffinityConfig, AutoRouteConfig, CaseInsensitive


### 第 121 次发布

发布时间：2026-12-03 02:55:16

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateEngine](https://cloud.tencent.com/document/api/1364/75218)

	* 新增入参：ZooKeeperConfigInfoList


新增数据结构：

* [ZooKeeperConfigInfo](https://cloud.tencent.com/document/api/1364/54942#ZooKeeperConfigInfo)

修改数据结构：

* [SREInstance](https://cloud.tencent.com/document/api/1364/54942#SREInstance)

	* 新增成员：TagInfos


### 第 120 次发布

发布时间：2026-11-26 03:16:36

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCloudNativeAPIGateways](https://cloud.tencent.com/document/api/1364/96752)

	* 新增入参：EnableRegionFilter


### 第 119 次发布

发布时间：2026-11-25 02:48:10

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCloudNativeAPIGatewayRoutes](https://cloud.tencent.com/document/api/1364/94842)

	* 新增入参：ServiceId


修改数据结构：

* [LimitRule](https://cloud.tencent.com/document/api/1364/54942#LimitRule)

	* 新增成员：Enabled




## TSF-应用管理&Consul(tsf) 版本：2018-03-26

### 第 148 次发布

发布时间：2026-12-08 05:08:40

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ObservabilityConfig](https://cloud.tencent.com/document/api/649/36099#ObservabilityConfig)

修改数据结构：

* [ContainerGroupDeploy](https://cloud.tencent.com/document/api/649/36099#ContainerGroupDeploy)

	* 新增成员：MeshSidecarVersion, ContainerKind, CpClusterId, DeployDesc, ImagePullSecretList, K8sNamespaceName, ObservabilityConfig, Partition, PodManagementPolicyType, RepoNameFromDB, RestartPolicy, RunArg, RunCommand, ServiceGovernanceConfig, StaticIpEnabled, TagNameFromDB, TsfDefaultEnvs, UpdatedNum, VolumeInfoList, VolumeMountInfoList, LifeCycleHookList, PrivilegeContainerEnable

* [ContainerGroupDetail](https://cloud.tencent.com/document/api/649/36099#ContainerGroupDetail)

* [ImageRepository](https://cloud.tencent.com/document/api/649/36099#ImageRepository)




## 语音合成(tts) 版本：2019-08-23

### 第 17 次发布

发布时间：2026-12-31 02:57:33

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTtsTask](https://cloud.tencent.com/document/api/1073/57373)

	* 新增入参：EnableLatex




## 视频内容安全(vm) 版本：2021-09-22

### 第 15 次发布

发布时间：2026-12-25 03:00:48

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateVideoModerationTask](https://cloud.tencent.com/document/api/1265/80017)

	* 新增入参：BizTag

* [DescribeTaskDetail](https://cloud.tencent.com/document/api/1265/80016)

	* 新增出参：BizTag


### 第 14 次发布

发布时间：2026-12-24 03:13:14

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [User](https://cloud.tencent.com/document/api/1265/80019#User)




## 视频内容安全(vm) 版本：2020-12-29



## 视频内容安全(vm) 版本：2020-07-09



## 云点播(vod) 版本：2024-07-18



## 云点播(vod) 版本：2018-07-17

### 第 307 次发布

发布时间：2026-12-30 03:02:09

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAigcHunyuan3DTask](https://cloud.tencent.com/document/api/266/138303)

	* 新增入参：ModelVersion, FaceStrictMode, SeamLess, TexRes, TexFmt, BakeLighting, AoStrength, AddRma, Footnote

* [DescribeCDNStatDetails](https://cloud.tencent.com/document/api/266/50519)

	* 新增入参：SubAppIds

* [DescribeCDNUsageData](https://cloud.tencent.com/document/api/266/38291)

	* 新增入参：SubAppIds


修改数据结构：

* [AigcHunyuan3DTaskInput](https://cloud.tencent.com/document/api/266/31773#AigcHunyuan3DTaskInput)

	* 新增成员：ModelVersion, FaceStrictMode, SeamLess, TexRes, TexFmt, BakeLighting, AoStrength, AddRma, Footnote


### 第 306 次发布

发布时间：2026-12-29 02:58:57

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAigcAudioTask](https://cloud.tencent.com/document/api/266/131376)

	* 新增入参：ImageInfos


新增数据结构：

* [AigcAudioReferenceImageInfo](https://cloud.tencent.com/document/api/266/31773#AigcAudioReferenceImageInfo)

修改数据结构：

* [AigcAudioReferenceAudioInfo](https://cloud.tencent.com/document/api/266/31773#AigcAudioReferenceAudioInfo)

	* 新增成员：ReferenceType

* [AigcAudioTaskInput](https://cloud.tencent.com/document/api/266/31773#AigcAudioTaskInput)

	* 新增成员：ImageInfos


### 第 305 次发布

发布时间：2026-12-22 02:56:33

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CloneViral](https://cloud.tencent.com/document/api/266/142592)

### 第 304 次发布

发布时间：2026-12-17 03:27:05

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [VideoCharacterSwap](https://cloud.tencent.com/document/api/266/142398)
* [VideoFaceSwap](https://cloud.tencent.com/document/api/266/142397)

### 第 303 次发布

发布时间：2026-12-15 03:01:34

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTaskDetail](https://cloud.tencent.com/document/api/266/33431)

	* 新增出参：VideoFaceSwapTask, VideoCharacterSwapTask


新增数据结构：

* [FaceSwapPerson](https://cloud.tencent.com/document/api/266/31773#FaceSwapPerson)
* [VideoCharacterSwap](https://cloud.tencent.com/document/api/266/31773#VideoCharacterSwap)
* [VideoCharacterSwapInput](https://cloud.tencent.com/document/api/266/31773#VideoCharacterSwapInput)
* [VideoCharacterSwapOutput](https://cloud.tencent.com/document/api/266/31773#VideoCharacterSwapOutput)
* [VideoCharacterSwapOutputConfig](https://cloud.tencent.com/document/api/266/31773#VideoCharacterSwapOutputConfig)
* [VideoCharacterSwapOutputFileInfo](https://cloud.tencent.com/document/api/266/31773#VideoCharacterSwapOutputFileInfo)
* [VideoFaceSwap](https://cloud.tencent.com/document/api/266/31773#VideoFaceSwap)
* [VideoFaceSwapInput](https://cloud.tencent.com/document/api/266/31773#VideoFaceSwapInput)
* [VideoFaceSwapOutput](https://cloud.tencent.com/document/api/266/31773#VideoFaceSwapOutput)
* [VideoFaceSwapOutputConfig](https://cloud.tencent.com/document/api/266/31773#VideoFaceSwapOutputConfig)
* [VideoFaceSwapOutputFileInfo](https://cloud.tencent.com/document/api/266/31773#VideoFaceSwapOutputFileInfo)

### 第 302 次发布

发布时间：2026-12-14 02:59:23

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [AigcImageTaskSvgUsage](https://cloud.tencent.com/document/api/266/31773#AigcImageTaskSvgUsage)
* [AigcImageTaskUsage](https://cloud.tencent.com/document/api/266/31773#AigcImageTaskUsage)

修改数据结构：

* [AdaptiveDynamicStreamingTaskInput](https://cloud.tencent.com/document/api/266/31773#AdaptiveDynamicStreamingTaskInput)

	* 新增成员：OutputObjectPath

* [AigcImageTaskOutput](https://cloud.tencent.com/document/api/266/31773#AigcImageTaskOutput)

	* 新增成员：Usage, SvgUsage

* [TranscodeTaskInput](https://cloud.tencent.com/document/api/266/31773#TranscodeTaskInput)

	* 新增成员：OutputObjectPath


### 第 301 次发布

发布时间：2026-12-08 05:14:45

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeTaskDetail](https://cloud.tencent.com/document/api/266/33431)

	* 新增出参：CloneViralTask

* [PullUpload](https://cloud.tencent.com/document/api/266/35575)

	* 新增入参：Tags


新增数据结构：

* [CloneViralContent](https://cloud.tencent.com/document/api/266/31773#CloneViralContent)
* [CloneViralInputFileInfo](https://cloud.tencent.com/document/api/266/31773#CloneViralInputFileInfo)
* [CloneViralOutputConfig](https://cloud.tencent.com/document/api/266/31773#CloneViralOutputConfig)
* [CloneViralPersona](https://cloud.tencent.com/document/api/266/31773#CloneViralPersona)
* [CloneViralProduct](https://cloud.tencent.com/document/api/266/31773#CloneViralProduct)
* [CloneViralReference](https://cloud.tencent.com/document/api/266/31773#CloneViralReference)
* [CloneViralTask](https://cloud.tencent.com/document/api/266/31773#CloneViralTask)
* [CloneViralTaskInput](https://cloud.tencent.com/document/api/266/31773#CloneViralTaskInput)
* [CloneViralTaskOutput](https://cloud.tencent.com/document/api/266/31773#CloneViralTaskOutput)
* [CloneViralTaskOutputFileInfo](https://cloud.tencent.com/document/api/266/31773#CloneViralTaskOutputFileInfo)

修改数据结构：

* [EventContent](https://cloud.tencent.com/document/api/266/31773#EventContent)

	* 新增成员：CloneViralCompleteEvent


### 第 300 次发布

发布时间：2026-12-07 03:18:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SearchMediaBySemantics](https://cloud.tencent.com/document/api/266/126287)

	* 新增入参：ClassIds


### 第 299 次发布

发布时间：2026-12-01 03:14:03

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [ImageMaskInfo](https://cloud.tencent.com/document/api/266/31773#ImageMaskInfo)

修改数据结构：

* [ProcessImageAsyncInputExtendedParameter](https://cloud.tencent.com/document/api/266/31773#ProcessImageAsyncInputExtendedParameter)

	* 新增成员：MaskInfo


### 第 298 次发布

发布时间：2026-11-23 02:56:24

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AigcVideoTaskOutput](https://cloud.tencent.com/document/api/266/31773#AigcVideoTaskOutput)

	* 新增成员：TotalInputVideoDuration




## 私有网络(vpc) 版本：2017-03-12

### 第 323 次发布

发布时间：2026-12-29 03:01:42

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [ModifyNetworkInterfaceAttribute](https://cloud.tencent.com/document/api/215/15815)

	* 新增入参：ConnectionTrackingSpecification


新增数据结构：

* [ConnectionTrackingSpecification](https://cloud.tencent.com/document/api/215/15824#ConnectionTrackingSpecification)

### 第 322 次发布

发布时间：2026-12-25 03:03:29

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateVpcEndPoint](https://cloud.tencent.com/document/api/215/54685)

	* 新增入参：TerminationProtection, TrafficProtection

* [DeleteNetworkInterface](https://cloud.tencent.com/document/api/215/15822)

	* 新增入参：SkipTerminationProtection

* [DeleteVpcEndPoint](https://cloud.tencent.com/document/api/215/54682)

	* 新增入参：SkipTerminationProtection

* [DetachNetworkInterface](https://cloud.tencent.com/document/api/215/15816)

	* 新增入参：SkipTerminationProtection

* [ModifyVpcEndPointAttribute](https://cloud.tencent.com/document/api/215/54674)

	* 新增入参：TerminationProtection, TrafficProtection


修改数据结构：

* [EndPoint](https://cloud.tencent.com/document/api/215/15824#EndPoint)

	* 新增成员：TerminationProtection, TrafficProtection


### 第 321 次发布

发布时间：2026-12-24 03:16:15

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateNatGateway](https://cloud.tencent.com/document/api/215/36721)

	* 新增入参：ClientToken

* [CreatePrivateNatGateway](https://cloud.tencent.com/document/api/215/107904)

	* 新增入参：ClientToken


### 第 320 次发布

发布时间：2026-12-23 03:06:01

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DeleteSecurityGroups](https://cloud.tencent.com/document/api/215/142670)

### 第 319 次发布

发布时间：2026-12-18 03:02:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeCcnPolicyBasedRoutingRule](https://cloud.tencent.com/document/api/215/128625)

	* 新增入参：Filters


修改数据结构：

* [CrossBorderCompliance](https://cloud.tencent.com/document/api/215/15824#CrossBorderCompliance)

	* 新增成员：AccountType


### 第 318 次发布

发布时间：2026-12-17 03:30:32

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeNatGatewayFlowMonitorDetail](https://cloud.tencent.com/document/api/215/117599)

	* 新增入参：PrivateIpAddress


修改数据结构：

* [NatGatewayFlowMonitorDetail](https://cloud.tencent.com/document/api/215/15824#NatGatewayFlowMonitorDetail)

	* 新增成员：InBandwidthLimit, OutBandwidthLimit


### 第 317 次发布

发布时间：2026-12-03 03:02:01

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeVpnGatewaySslServerLogs](https://cloud.tencent.com/document/api/215/141774)

修改数据结构：

* [CCN](https://cloud.tencent.com/document/api/215/15824#CCN)

	* 新增成员：PostpaidBillingStatus


### 第 316 次发布

发布时间：2026-11-24 04:23:32

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [SecurityGroup](https://cloud.tencent.com/document/api/215/15824#SecurityGroup)

	* 新增成员：ServiceManaged




## Web 应用防火墙(waf) 版本：2018-01-25

### 第 176 次发布

发布时间：2026-12-22 03:02:38

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeSkillSecScanResult](https://cloud.tencent.com/document/api/627/131908)

	* 新增出参：ResultCode, AppSecResult, ContentSecResult, LinkSecResult, VirusDetectionResult

* [UploadSkillSecScan](https://cloud.tencent.com/document/api/627/131907)

	* 新增入参：FileUrl

	* <font color="#dd0000">**修改入参**：</font>FileData


新增数据结构：

* [SkillAppSecResult](https://cloud.tencent.com/document/api/627/53609#SkillAppSecResult)
* [SkillContentSecResult](https://cloud.tencent.com/document/api/627/53609#SkillContentSecResult)
* [SkillLinkSecResult](https://cloud.tencent.com/document/api/627/53609#SkillLinkSecResult)
* [SkillVirusDetectionResult](https://cloud.tencent.com/document/api/627/53609#SkillVirusDetectionResult)

### 第 175 次发布

发布时间：2026-12-18 03:05:20

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [AddBlockPage](https://cloud.tencent.com/document/api/627/142452)
* [AddResponsePage](https://cloud.tencent.com/document/api/627/142451)
* [DeleteBlockPage](https://cloud.tencent.com/document/api/627/142450)
* [DeleteResponsePage](https://cloud.tencent.com/document/api/627/142449)
* [DescribeCustomPage](https://cloud.tencent.com/document/api/627/142448)
* [DescribeCustomPageRule](https://cloud.tencent.com/document/api/627/142447)

新增数据结构：

* [CustomHeader](https://cloud.tencent.com/document/api/627/53609#CustomHeader)
* [CustomPageItem](https://cloud.tencent.com/document/api/627/53609#CustomPageItem)
* [CustomPageRuleItem](https://cloud.tencent.com/document/api/627/53609#CustomPageRuleItem)

### 第 174 次发布

发布时间：2026-12-02 03:04:08

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AfterPayInstanceInfo](https://cloud.tencent.com/document/api/627/53609#AfterPayInstanceInfo)

	* 新增成员：RCEExtendPkg




## 数据开发治理平台 WeData(wedata) 版本：2025-08-06

### 第 30 次发布

发布时间：2026-12-23 03:14:33

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127267)

	* 新增入参：RetryConfig

* [CreateTriggerWorkflowRun](https://cloud.tencent.com/document/api/1267/129123)

	* 新增入参：ExecuteType

* [ListTriggerWorkflows](https://cloud.tencent.com/document/api/1267/127249)

	* 新增入参：LabelKeyIds, LabelValueIds

* [UpdateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127241)

	* 新增入参：RetryConfig


新增数据结构：

* [WorkflowRetryConfig](https://cloud.tencent.com/document/api/1267/123643#WorkflowRetryConfig)

修改数据结构：

* [TriggerTaskRunBrief](https://cloud.tencent.com/document/api/1267/123643#TriggerTaskRunBrief)

	* 新增成员：ServerlessResourceSpec, ServerlessImageId, ServerlessImageName

* [TriggerWorkflowDetail](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowDetail)

	* 新增成员：RetryConfig

* [TriggerWorkflowInfo](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowInfo)

	* 新增成员：WorkflowLabels

* [UpdateTriggerWorkflowPartially](https://cloud.tencent.com/document/api/1267/123643#UpdateTriggerWorkflowPartially)

	* 新增成员：RetryConfig


### 第 29 次发布

发布时间：2026-11-25 03:03:14

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127267)

	* 新增入参：WorkflowLabels

* [ListCodeFolderContents](https://cloud.tencent.com/document/api/1267/123602)

	* 新增入参：SubmitStatusFilter

* [UpdateTriggerWorkflow](https://cloud.tencent.com/document/api/1267/127241)

	* 新增入参：WorkflowLabels


新增数据结构：

* [TriggerTableUpdateRecord](https://cloud.tencent.com/document/api/1267/123643#TriggerTableUpdateRecord)
* [WorkflowLabel](https://cloud.tencent.com/document/api/1267/123643#WorkflowLabel)

修改数据结构：

* [TriggerTaskRunBrief](https://cloud.tencent.com/document/api/1267/123643#TriggerTaskRunBrief)

	* 新增成员：TriggerTableUpdateRecords

* [TriggerWorkflowDetail](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowDetail)

	* 新增成员：WorkflowLabels

* [TriggerWorkflowRunBrief](https://cloud.tencent.com/document/api/1267/123643#TriggerWorkflowRunBrief)

	* 新增成员：TriggerTableUpdateRecords, WorkflowLabels

* [UpdateTriggerWorkflowPartially](https://cloud.tencent.com/document/api/1267/123643#UpdateTriggerWorkflowPartially)

	* 新增成员：WorkflowLabels

* [WorkflowTriggerConfig](https://cloud.tencent.com/document/api/1267/123643#WorkflowTriggerConfig)

	* 新增成员：TableQualifiers, TriggerPolicy




## 数据开发治理平台 WeData(wedata) 版本：2021-08-20

### 第 215 次发布

发布时间：2026-12-28 03:07:37

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeDataSourceList](https://cloud.tencent.com/document/api/1267/80897)

	* 新增入参：ProjectId


### 第 214 次发布

发布时间：2026-12-23 03:11:36

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateTaskVersionDs](https://cloud.tencent.com/document/api/1267/101692)

	* 新增入参：SelectedSonTaskIds


修改数据结构：

* [WorkflowDsDTO](https://cloud.tencent.com/document/api/1267/76336#WorkflowDsDTO)

	* 新增成员：TriggerMode


### 第 213 次发布

发布时间：2026-12-21 03:06:31

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [RestoreRecycleBinFiles](https://cloud.tencent.com/document/api/1267/142503)

新增数据结构：

* [RecycleFileReq](https://cloud.tencent.com/document/api/1267/76336#RecycleFileReq)
* [RestoreFileDto](https://cloud.tencent.com/document/api/1267/76336#RestoreFileDto)

### 第 212 次发布

发布时间：2026-12-04 03:07:56

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [DescribeTableMetasWithoutColumn](https://cloud.tencent.com/document/api/1267/141829)

新增数据结构：

* [TableMetaNoColumn](https://cloud.tencent.com/document/api/1267/76336#TableMetaNoColumn)

### 第 211 次发布

发布时间：2026-12-03 03:07:37

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [InstanceLifeCycleOpsDto](https://cloud.tencent.com/document/api/1267/76336#InstanceLifeCycleOpsDto)

	* 新增成员：ServerlessResourceSpec, ServerlessImageId, ServerlessImageName


### 第 210 次发布

发布时间：2026-11-25 03:00:18

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [WorkflowLabel](https://cloud.tencent.com/document/api/1267/76336#WorkflowLabel)

修改数据结构：

* [WorkflowDsDTO](https://cloud.tencent.com/document/api/1267/76336#WorkflowDsDTO)

	* 新增成员：WorkflowLabels


### 第 209 次发布

发布时间：2026-11-23 03:04:33

本次发布包含了以下内容：

改善已有的文档。

新增数据结构：

* [LogDiagnosisRules](https://cloud.tencent.com/document/api/1267/76336#LogDiagnosisRules)

修改数据结构：

* [InstanceLogInfoOpsDto](https://cloud.tencent.com/document/api/1267/76336#InstanceLogInfoOpsDto)

	* 新增成员：LogDiagnosisRules




## WorkBuddy Enterprise(workbuddyenterprise) 版本：2026-07-09

### 第 17 次发布

发布时间：2026-12-30 03:14:58

本次发布包含了以下内容：

改善已有的文档。

修改数据结构：

* [AgentVersionItem](https://cloud.tencent.com/document/api/1831/138580#AgentVersionItem)

	* 新增成员：Operator


### 第 16 次发布

发布时间：2026-12-21 14:38:24

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [ModifyAgentSession](https://cloud.tencent.com/document/api/1831/142518)

修改接口：

* [DescribeScheduledTask](https://cloud.tencent.com/document/api/1831/140482)

	* 新增出参：FrequencyType, ScheduleDesc


修改数据结构：

* [ScheduledTaskLogSummary](https://cloud.tencent.com/document/api/1831/138580#ScheduledTaskLogSummary)

	* 新增成员：Creator

* [ScheduledTaskSummary](https://cloud.tencent.com/document/api/1831/138580#ScheduledTaskSummary)

	* 新增成员：Description, FrequencyType, ScheduleDesc, Creator


### 第 15 次发布

发布时间：2026-12-17 03:43:46

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgentSession](https://cloud.tencent.com/document/api/1831/138630)

	* 新增入参：SessionConfig


新增数据结构：

* [SessionConfig](https://cloud.tencent.com/document/api/1831/138580#SessionConfig)
* [SessionConfigEnv](https://cloud.tencent.com/document/api/1831/138580#SessionConfigEnv)
* [SessionConfigEnvSet](https://cloud.tencent.com/document/api/1831/138580#SessionConfigEnvSet)
* [SessionConfigExpert](https://cloud.tencent.com/document/api/1831/138580#SessionConfigExpert)
* [SessionConfigExpertSet](https://cloud.tencent.com/document/api/1831/138580#SessionConfigExpertSet)
* [SessionConfigMCP](https://cloud.tencent.com/document/api/1831/138580#SessionConfigMCP)
* [SessionConfigMCPJson](https://cloud.tencent.com/document/api/1831/138580#SessionConfigMCPJson)
* [SessionConfigMCPSet](https://cloud.tencent.com/document/api/1831/138580#SessionConfigMCPSet)
* [SessionConfigSkill](https://cloud.tencent.com/document/api/1831/138580#SessionConfigSkill)
* [SessionConfigSkillSet](https://cloud.tencent.com/document/api/1831/138580#SessionConfigSkillSet)
* [SessionConfigSystemPrompt](https://cloud.tencent.com/document/api/1831/138580#SessionConfigSystemPrompt)

### 第 14 次发布

发布时间：2026-12-15 03:14:21

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgent](https://cloud.tencent.com/document/api/1831/138579)

	* 新增入参：CapabilityIntro


新增数据结构：

* [CapabilityBlock](https://cloud.tencent.com/document/api/1831/138580#CapabilityBlock)
* [CapabilityIntro](https://cloud.tencent.com/document/api/1831/138580#CapabilityIntro)

修改数据结构：

* [SkillItem](https://cloud.tencent.com/document/api/1831/138580#SkillItem)

	* 新增成员：Status, ScanStatus


### 第 13 次发布

发布时间：2026-12-11 03:55:34

本次发布包含了以下内容：

改善已有的文档。

新增接口：

* [CreateAgentMemoryEdit](https://cloud.tencent.com/document/api/1831/142222)
* [CreateAgentMemoryEvolutionReview](https://cloud.tencent.com/document/api/1831/142221)
* [CreateAgentMemoryImport](https://cloud.tencent.com/document/api/1831/142220)
* [DescribeAgentMemoryEvolution](https://cloud.tencent.com/document/api/1831/142219)
* [DescribeAgentMemoryEvolutionList](https://cloud.tencent.com/document/api/1831/142218)
* [DescribeAgentMemorySummary](https://cloud.tencent.com/document/api/1831/142217)
* [DescribeMemoryEvolutionReviewList](https://cloud.tencent.com/document/api/1831/142216)
* [ModifyAgentMemoryEvolutionChange](https://cloud.tencent.com/document/api/1831/142215)
* [UploadSessionAttachment](https://cloud.tencent.com/document/api/1831/142213)

新增数据结构：

* [MemberRef](https://cloud.tencent.com/document/api/1831/138580#MemberRef)
* [MemoryConflictDecision](https://cloud.tencent.com/document/api/1831/138580#MemoryConflictDecision)
* [MemoryEditStatus](https://cloud.tencent.com/document/api/1831/138580#MemoryEditStatus)
* [MemoryEvolution](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolution)
* [MemoryEvolutionChange](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionChange)
* [MemoryEvolutionConflict](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionConflict)
* [MemoryEvolutionReview](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionReview)
* [MemoryEvolutionSide](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionSide)
* [MemoryEvolutionSource](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionSource)
* [MemoryEvolutionTodo](https://cloud.tencent.com/document/api/1831/138580#MemoryEvolutionTodo)
* [MemoryImportStatus](https://cloud.tencent.com/document/api/1831/138580#MemoryImportStatus)
* [MemoryScopeSummary](https://cloud.tencent.com/document/api/1831/138580#MemoryScopeSummary)
* [MessageEventContentBlock](https://cloud.tencent.com/document/api/1831/138580#MessageEventContentBlock)
* [UploadHeader](https://cloud.tencent.com/document/api/1831/138580#UploadHeader)

修改数据结构：

* [AgentVersionItem](https://cloud.tencent.com/document/api/1831/138580#AgentVersionItem)

	* 新增成员：Description

* [MessageEventMessage](https://cloud.tencent.com/document/api/1831/138580#MessageEventMessage)

	* 新增成员：ContentBlockSet


### 第 12 次发布

发布时间：2026-12-01 03:29:01

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [DescribeAgent](https://cloud.tencent.com/document/api/1831/138577)

	* 新增出参：CreatorUin, MemoryEnabled, MemoryEvolutionEnabled

* [ModifyAgent](https://cloud.tencent.com/document/api/1831/138575)

	* 新增入参：MemoryEnabled, MemoryEvolutionEnabled


### 第 11 次发布

发布时间：2026-11-30 05:48:43

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgent](https://cloud.tencent.com/document/api/1831/138579)

	* 新增入参：MemoryEnabled


修改数据结构：

* [AgentItem](https://cloud.tencent.com/document/api/1831/138580#AgentItem)

	* 新增成员：MemoryEnabled


### 第 10 次发布

发布时间：2026-11-24 04:45:22

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [CreateAgentSession](https://cloud.tencent.com/document/api/1831/138630)

	* 新增入参：MetricEntry

* [DeleteSessionArtifactList](https://cloud.tencent.com/document/api/1831/140523)

	* 新增入参：SessionId, ArtifactIds

	* 新增出参：DeletedCount

* [DescribeSessionArtifactDownloadUrl](https://cloud.tencent.com/document/api/1831/140522)

	* 新增入参：ArtifactId, ExpiredSeconds

	* 新增出参：DownloadUrl, ExpiredTime, FileName, FileSizeBytes, FileSha256

* [DescribeSessionArtifactList](https://cloud.tencent.com/document/api/1831/140521)

	* 新增入参：SessionId, Offset, Limit, Filters

	* 新增出参：TotalCount, ArtifactSet


新增数据结构：

* [SessionArtifactDetail](https://cloud.tencent.com/document/api/1831/138580#SessionArtifactDetail)



## 元宝搜索(wsa) 版本：2025-05-08

### 第 9 次发布

发布时间：2026-12-24 03:27:44

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SearchPro](https://cloud.tencent.com/document/api/1806/121811)

	* 新增入参：VersionID, SourceScope


### 第 8 次发布

发布时间：2026-12-04 03:13:34

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SearchPro](https://cloud.tencent.com/document/api/1806/121811)

	* 新增入参：NeedContent


### 第 7 次发布

发布时间：2026-11-23 03:09:52

本次发布包含了以下内容：

改善已有的文档。

修改接口：

* [SearchPro](https://cloud.tencent.com/document/api/1806/121811)

	* 新增入参：Switch




